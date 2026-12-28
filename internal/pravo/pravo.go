// Package pravo reads current redactions of acts from actual.pravo.gov.ru.
package pravo

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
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
	Initial  bool   // the act as it was published, without amendments
	State    string // what the portal says instead of "Действует", when the act is no longer in force
}

// inForce marks one redaction of an act. The portal also has a flag "actual",
// but it is false for acts that were never amended.
const inForce = "актуальная"

var publication = regexp.MustCompile(`publication\.pravo\.gov\.ru/Document/View/(\d+)$`)

// ErrNotTyped means that the portal has a card of a new act but no text yet.
// Its label "текст не готов" proves nothing: hundreds of old acts still carry
// it next to their full text.
var ErrNotTyped = errors.New("the portal has not typed the text yet")

// placeholder is what the portal shows instead of such a text.
const placeholder = "Подготовка текста редакции"

type redaction struct {
	ID       int64  `json:"redid"`
	Date     string `json:"reddate"` // YYYYMMDD
	Status   string `json:"redstatus"`
	State    string `json:"statename"`
	Complete bool   `json:"contentcomplete"`
	Caption  string `json:"redcaption"`
	Initial  bool   `json:"redinitial"`
}

func (c *Client) redactions(ctx context.Context, hash string) ([]redaction, error) {
	key, err := json.Marshal(map[string]string{"hash": hash, "ttl": "1"})
	if err != nil {
		return nil, err
	}
	body, err := c.get(ctx, "redactions/", url.Values{"t": {string(key)}})
	if err != nil {
		return nil, err
	}
	var reply struct {
		Redactions []redaction `json:"redactions"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return nil, fmt.Errorf("redactions of %s: %w", hash, err)
	}
	return reply.Redactions, nil
}

func (r redaction) export(hash string) (Redaction, error) {
	date, err := isoDate(r.Date)
	if err != nil {
		return Redaction{}, fmt.Errorf("redaction %d of %s: %w", r.ID, hash, err)
	}
	exported := Redaction{ID: r.ID, Date: date, Contents: r.Complete, Initial: r.Initial}
	if !strings.HasPrefix(r.State, "Действует") {
		exported.State = r.State
	}
	return exported, nil
}

// Current returns the only redaction marked as in force. The first entry of
// the portal's list may be a future one, so order is never trusted.
func (c *Client) Current(ctx context.Context, hash string) (Redaction, error) {
	all, err := c.redactions(ctx, hash)
	if err != nil {
		return Redaction{}, err
	}
	var current Redaction
	found := 0
	for _, r := range all {
		if r.Status != inForce {
			continue
		}
		found++
		if current, err = r.export(hash); err != nil {
			return Redaction{}, err
		}
	}
	if found != 1 {
		return Redaction{}, fmt.Errorf("redactions of %s: %d marked as current among %d, want exactly 1", hash, found, len(all))
	}
	for _, r := range all {
		date, err := isoDate(r.Date)
		if err == nil && date > current.Date && (current.Next == "" || date < current.Next) {
			current.Next = date
		}
	}
	return current, nil
}

// Original returns an act as it was published, even when it is not in force yet.
func (c *Client) Original(ctx context.Context, hash string) (Redaction, error) {
	all, err := c.redactions(ctx, hash)
	if err != nil {
		return Redaction{}, err
	}
	if len(all) == 0 {
		return Redaction{}, fmt.Errorf("redactions of %s: the list is empty", hash)
	}
	// The portal does not mark the original one of some acts.
	return slices.MinFunc(all, func(a, b redaction) int { return cmp.Compare(a.Date, b.Date) }).export(hash)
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

// Publication returns the number of the official publication of an act.
func (c *Client) Publication(ctx context.Context, hash string) (string, error) {
	key, err := json.Marshal(map[string]string{"hash": hash, "ttl": "1"})
	if err != nil {
		return "", err
	}
	body, err := c.get(ctx, "card/", url.Values{"t": {string(key)}})
	if err != nil {
		return "", err
	}
	var card struct {
		Address string `json:"docimagepath"`
	}
	if err := json.Unmarshal(body, &card); err != nil {
		return "", fmt.Errorf("card of %s: %w", hash, err)
	}
	number := publication.FindStringSubmatch(card.Address)
	if number == nil {
		return "", fmt.Errorf("card of %s: %q is not an address of a publication", hash, card.Address)
	}
	return number[1], nil
}

// Text returns the raw redtext reply of a redaction.
func (c *Client) Text(ctx context.Context, redaction int64) ([]byte, error) {
	body, err := c.get(ctx, "redtext", url.Values{"t": {strconv.FormatInt(redaction, 10)}, "ttl": {"1"}})
	if err != nil {
		return nil, err
	}
	var reply struct {
		Text string `json:"redtext"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return nil, fmt.Errorf("text of redaction %d: %w", redaction, err)
	}
	if strings.Contains(reply.Text, placeholder) {
		return nil, fmt.Errorf("redaction %d: %w", redaction, ErrNotTyped)
	}
	return body, nil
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
