// Package pravo reads current redactions of acts from actual.pravo.gov.ru.
package pravo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/meoyawn/rulaw/internal/web"
)

// DefaultBaseURL is the portal's API root.
const DefaultBaseURL = "http://actual.pravo.gov.ru:8000/api/ebpi/"

// DefaultCodesPage is the portal's official list of codes.
const DefaultCodesPage = "http://pravo.gov.ru/codex/"

// Client fetches portal JSON.
type Client struct {
	Web       *web.Client
	BaseURL   string
	CodesPage string
}

// Redaction is the version of an act that is in force.
type Redaction struct {
	ID       int64
	Date     string // YYYY-MM-DD
	Next     string // date of the nearest future redaction, if the portal has one
	Contents bool   // the portal has finished the table of contents
	State    string // what the portal says instead of "Действует", when the act is no longer in force
}

// inForce marks one redaction of an act. The portal also has a flag "actual",
// but it is false for acts that were never amended.
const inForce = "актуальная"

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
			Status   string `json:"redstatus"`
			State    string `json:"statename"`
			Complete bool   `json:"contentcomplete"`
		} `json:"redactions"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return Redaction{}, fmt.Errorf("redactions of %s: %w", hash, err)
	}
	var current Redaction
	found := 0
	for _, r := range reply.Redactions {
		if r.Status != inForce {
			continue
		}
		found++
		date, err := isoDate(r.Date)
		if err != nil {
			return Redaction{}, fmt.Errorf("redaction %d of %s: %w", r.ID, hash, err)
		}
		current = Redaction{ID: r.ID, Date: date, Contents: r.Complete}
		if !strings.HasPrefix(r.State, "Действует") {
			current.State = r.State
		}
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
	body, err := c.Web.Get(ctx, c.CodesPage, nil)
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
	return c.Web.Get(ctx, c.BaseURL+path+"?"+query.Encode(), func(body []byte) error {
		if !json.Valid(body) {
			return fmt.Errorf("reply of %d bytes is not valid JSON", len(body))
		}
		return nil
	})
}
