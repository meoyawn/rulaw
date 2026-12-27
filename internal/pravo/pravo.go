// Package pravo reads current redactions of acts from actual.pravo.gov.ru.
package pravo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the portal's API root.
const DefaultBaseURL = "http://actual.pravo.gov.ru:8000/api/ebpi/"

// DefaultCodesPage is the portal's official list of codes.
const DefaultCodesPage = "http://pravo.gov.ru/codex/"

const attempts = 4

// Client fetches portal JSON. HTTP must be set by the caller.
type Client struct {
	HTTP      *http.Client
	BaseURL   string
	CodesPage string
	// RetryDelay is the pause before the second attempt; it doubles afterwards.
	RetryDelay time.Duration
}

// Redaction is the version of an act that is in force.
type Redaction struct {
	ID   int64
	Date string // YYYY-MM-DD
	Next string // date of the nearest future redaction, if the portal has one
}

// Current returns the only redaction marked as in force. The first entry of
// the portal's list may be a future one, so order is never trusted.
func (c *Client) Current(ctx context.Context, hash string) (Redaction, error) {
	key, err := json.Marshal(map[string]string{"hash": hash, "ttl": "1"})
	if err != nil {
		return Redaction{}, err
	}
	body, err := c.get(ctx, "redactions/", url.Values{"t": {string(key)}})
	if err != nil {
		return Redaction{}, err
	}
	var reply struct {
		Redactions []struct {
			ID       int64  `json:"redid"`
			Date     string `json:"reddate"` // YYYYMMDD
			Actual   bool   `json:"actual"`
			Complete bool   `json:"contentcomplete"`
		} `json:"redactions"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return Redaction{}, fmt.Errorf("redactions of %s: %w", hash, err)
	}
	var current Redaction
	found := 0
	for _, r := range reply.Redactions {
		if !r.Actual {
			continue
		}
		found++
		if !r.Complete {
			return Redaction{}, fmt.Errorf("redaction %d of %s: portal marks its content as incomplete", r.ID, hash)
		}
		date, err := isoDate(r.Date)
		if err != nil {
			return Redaction{}, fmt.Errorf("redaction %d of %s: %w", r.ID, hash, err)
		}
		current = Redaction{ID: r.ID, Date: date}
	}
	if found != 1 {
		return Redaction{}, fmt.Errorf("redactions of %s: %d marked as current among %d, want exactly 1", hash, found, len(reply.Redactions))
	}
	for _, r := range reply.Redactions {
		date, err := isoDate(r.Date)
		if err == nil && date > current.Date && (current.Next == "" || date < current.Next) {
			current.Next = date
		}
	}
	return current, nil
}

func isoDate(compact string) (string, error) {
	date, err := time.Parse("20060102", compact)
	if err != nil {
		return "", fmt.Errorf("date %q: %w", compact, err)
	}
	return date.Format(time.DateOnly), nil
}

var catalogLink = regexp.MustCompile(`content\.html#hash=([0-9a-f]{64})[^>]*class="codex-item-text__link">([^<]*)`)

// Catalog lists the codes on the portal's codes page: hash to title.
func (c *Client) Catalog(ctx context.Context) (map[string]string, error) {
	body, err := c.once(ctx, c.CodesPage)
	if err != nil {
		return nil, fmt.Errorf("codes page %s: %w", c.CodesPage, err)
	}
	titles := map[string]string{}
	for _, m := range catalogLink.FindAllSubmatch(body, -1) {
		titles[string(m[1])] = strings.TrimSpace(string(m[2]))
	}
	if len(titles) == 0 {
		return nil, fmt.Errorf("codes page %s: no codes found, its layout has changed", c.CodesPage)
	}
	return titles, nil
}

// Text returns the raw redtext reply of a redaction.
func (c *Client) Text(ctx context.Context, redaction int64) ([]byte, error) {
	return c.get(ctx, "redtext", url.Values{"t": {strconv.FormatInt(redaction, 10)}, "ttl": {"1"}})
}

// Contents returns the raw getcontent reply of a redaction.
func (c *Client) Contents(ctx context.Context, redaction int64) ([]byte, error) {
	return c.get(ctx, "getcontent/", url.Values{"rdk": {strconv.FormatInt(redaction, 10)}})
}

func (c *Client) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	query.Set("bpa", "ebpi")
	address := c.BaseURL + path + "?" + query.Encode()
	delay := c.RetryDelay
	var last error
	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
			delay *= 2
		}
		body, err := c.once(ctx, address)
		if err == nil && !json.Valid(body) {
			err = fmt.Errorf("reply of %d bytes is not valid JSON", len(body))
		}
		if err == nil {
			return body, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		last = err
	}
	return nil, fmt.Errorf("portal request %s failed %d times: %w", path, attempts, last)
}

func (c *Client) once(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}
