package pravo

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"
)

// Listed is an act in the portal's search results.
type Listed struct {
	Hash    string `json:"dochash"`
	Name    string `json:"docnames"`
	Kind    string `json:"docpassing"` // "Указ Президента … от 01.02.2024 № 5"
	State   string `json:"docstate"`
	Signed  string `json:"docpass0date"`
	Number  string `json:"docpass0number"`
	Image   string `json:"docimagepath"` // page of the official publication
	Amended bool   `json:"-"`
}

const (
	amended   = "Действует с изменениями"
	unchanged = "Действует без изменений"
	future    = "Не вступил в силу" // the portal counts these among acts in force
	pageSize  = 1000
	atOnce    = 4
)

// Attributes of the portal's search.
const (
	byKind  = 4
	byState = 14
	order   = 999
)

// InForce lists acts of a kind that are in force today. The portal's own search page
// also asks for changes after 01.07.2022 and so hides most of the acts.
func (c *Client) InForce(ctx context.Context, kind int) ([]Listed, error) {
	pages, err := c.slow().inForce(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("acts of kind %d: %w", kind, err)
	}
	return pages, nil
}

func (c *Client) slow() *Client {
	patient, copied := *c.Web, *c
	patient.Slow = true
	copied.Web = &patient
	return &copied
}

func (c *Client) inForce(ctx context.Context, kind int) ([]Listed, error) {
	first, total, err := c.page(ctx, kind, 1)
	if err != nil {
		return nil, err
	}
	pages := make([][]Listed, max(1, (total+pageSize-1)/pageSize))
	pages[0] = first
	requests, ctx := errgroup.WithContext(ctx)
	requests.SetLimit(atOnce)
	for i := 1; i < len(pages); i++ {
		requests.Go(func() (err error) {
			pages[i], _, err = c.page(ctx, kind, i+1)
			return err
		})
	}
	if err := requests.Wait(); err != nil {
		return nil, err
	}
	all := slices.Concat(pages...)
	slices.SortFunc(all, func(a, b Listed) int { return cmp.Compare(a.Hash, b.Hash) })
	all = slices.CompactFunc(all, func(a, b Listed) bool { return a.Hash == b.Hash })
	if len(all) != total { // an incomplete list would delete acts
		return nil, fmt.Errorf("the portal listed %d acts and promised %d", len(all), total)
	}
	return slices.DeleteFunc(all, func(a Listed) bool { return a.State == future }), nil
}

// Recent returns the newest acts of a kind that are in force or will be: the
// number of the official publication to the hash.
func (c *Client) Recent(ctx context.Context, kind int) (map[string]string, error) {
	acts, _, err := c.slow().page(ctx, kind, 1)
	if err != nil {
		return nil, fmt.Errorf("recent acts of kind %d: %w", kind, err)
	}
	hashes := map[string]string{}
	for _, a := range acts {
		if number := publication.FindStringSubmatch(a.Image); number != nil {
			hashes[number[1]] = a.Hash
		}
	}
	return hashes, nil
}

func (c *Client) page(ctx context.Context, kind, number int) ([]Listed, int, error) {
	type param struct{ Id, Param int }
	type condition struct {
		AttrId, AttrMode int
		Words            []any   `json:",omitempty"`
		IDParams         []param `json:",omitempty"`
	}
	query, err := json.Marshal([]condition{
		{AttrId: byKind, AttrMode: 1, IDParams: []param{{Id: kind}}},
		{AttrId: byState, AttrMode: 1, IDParams: []param{{Id: 2}, {Id: 3}}}, // without changes, with changes
		{AttrId: order, AttrMode: number, Words: []any{pageSize, "-date", "", 0, 0}},
	})
	if err != nil {
		return nil, 0, err
	}
	body, err := c.get(ctx, "attrsearch/", url.Values{"q": {string(query)}})
	if err != nil {
		return nil, 0, err
	}
	var reply struct {
		Count int      `json:"docscount"`
		Docs  []Listed `json:"docs"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return nil, 0, fmt.Errorf("page %d: %w", number, err)
	}
	for i := range reply.Docs {
		d := &reply.Docs[i]
		if d.State != amended && d.State != unchanged && d.State != future {
			return nil, 0, fmt.Errorf("act %s has the state %q, want acts in force", d.Hash, d.State)
		}
		d.Amended = d.State == amended
		if d.Signed, err = isoDate(d.Signed); err != nil {
			return nil, 0, fmt.Errorf("act %s: %w", d.Hash, err)
		}
		d.Name = strings.Join(strings.Fields(d.Name), " ")
		d.Kind = strings.Join(strings.Fields(d.Kind), " ")
	}
	return reply.Docs, reply.Count, nil
}
