package sources

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/catalog"
)

// Listed returns the acts of an official list that are worth keeping.
func (c *Client) Listed(ctx context.Context, address string) ([]catalog.Listed, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("address %q: %w", address, err)
	}
	switch u.Host {
	case "actual.pravo.gov.ru":
		return c.portalList(ctx, u)
	case "pravo.gov.ru":
		return c.bankList(ctx, u)
	case "www.vsrf.ru":
		return c.courtReviews(ctx)
	case "vs.tat.sudrf.ru":
		return c.regionalReviews(ctx, u)
	}
	return nil, fmt.Errorf("no way to list acts at %s", address)
}

func (c *Client) portalList(ctx context.Context, u *url.URL) (acts []catalog.Listed, _ error) {
	fragment, err := url.ParseQuery(u.Fragment)
	if err != nil {
		return nil, fmt.Errorf("address %q: %w", u, err)
	}
	for _, text := range strings.Split(fragment.Get("kinds"), ",") {
		kind, err := strconv.Atoi(text)
		if err != nil {
			return nil, fmt.Errorf("address %q: kind %q is not a number", u, text)
		}
		all, err := c.Portal.InForce(ctx, kind)
		if err != nil {
			return nil, err
		}
		for _, a := range all {
			if lasting(a, c.Now().Year()) {
				acts = append(acts, catalog.Listed{Address: "http://actual.pravo.gov.ru/content/content.html#hash=" + a.Hash + "&ttl=1", Number: a.Number, Signed: a.Signed, Title: a.Name})
			}
		}
	}
	return acts, nil
}

const (
	courtList    = "https://www.vsrf.ru/api/v1/documents?limit=100&page="
	courtPage    = "https://www.vsrf.ru/documents/all/"
	reviewsSince = "2012-01-01" // older ones explain codes that have been rewritten
)

var (
	review = pattern(`^(обзор|обобщение|разъяснения|ответы на вопросы|справка о практике)`)
	// practice of other courts, statistics and the court's own affairs
	notReview = pattern(`межгосударственн|статистич|оон|международн|европейск|евразийск|спч|дисциплинарн|квалификационн|иностранными гражданами|законодательства и судебной практики`)
)

// courtReviews lists the Supreme Court's reviews of practice.
func (c *Client) courtReviews(ctx context.Context) ([]catalog.Listed, error) {
	type document struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Accepted  string `json:"accepted"`
		Published string `json:"published"`
	}
	slow := *c.Web
	slow.Slow = true
	page := func(number int) (all []document, pages, total int, _ error) {
		body, err := slow.Get(ctx, courtList+strconv.Itoa(number), nil)
		if err != nil {
			return nil, 0, 0, err
		}
		var reply struct {
			Items []document `json:"items"`
			Pages int        `json:"pages"`
			Total int        `json:"total"`
		}
		if err := json.Unmarshal(body, &reply); err != nil {
			return nil, 0, 0, fmt.Errorf("documents of the Supreme Court, page %d: %w", number, err)
		}
		return reply.Items, reply.Pages, reply.Total, nil
	}
	first, count, total, err := page(1)
	if err != nil {
		return nil, err
	}
	pages := make([][]document, max(1, count))
	pages[0] = first
	var requests errgroup.Group
	requests.SetLimit(4)
	for i := 1; i < len(pages); i++ {
		requests.Go(func() (err error) {
			pages[i], _, _, err = page(i + 1)
			return err
		})
	}
	if err := requests.Wait(); err != nil {
		return nil, err
	}
	documents := slices.Concat(pages...)
	if len(documents) != total {
		return nil, fmt.Errorf("the Supreme Court listed %d documents and promised %d", len(documents), total)
	}
	var acts []catalog.Listed
	for _, d := range documents {
		title := strings.Join(strings.Fields(d.Name), " ")
		signed := latestDate(d.Accepted)
		if signed == "" {
			signed = latestDate(d.Published)
		}
		if review.MatchString(title) && !notReview.MatchString(title) && signed >= reviewsSince {
			acts = append(acts, catalog.Listed{Address: courtPage + strconv.Itoa(d.ID) + "/", Signed: signed, Title: title})
		}
	}
	if len(acts) == 0 {
		return nil, fmt.Errorf("no reviews among %d documents of the Supreme Court", total)
	}
	return acts, nil
}

func latestDate(text string) string {
	if m := dayMonth.FindStringSubmatch(text); m != nil {
		return m[3] + "-" + m[2] + "-" + m[1]
	}
	return ""
}

var (
	officeFile = regexp.MustCompile(`(?s)<a[^>]+href="([^"]+\.docx?)"[^>]*>(.*?)</a>`)
	quarter    = regexp.MustCompile(`([1-4]) кв\. (\d{4})`)
	tag        = regexp.MustCompile(`<[^>]*>`)
)

// regionalReviews lists files on the page of a regional court.
func (c *Client) regionalReviews(ctx context.Context, u *url.URL) (acts []catalog.Listed, _ error) {
	page, err := c.windows1251(ctx, u.String())
	if err != nil {
		return nil, err
	}
	for _, m := range officeFile.FindAllStringSubmatch(page, -1) {
		name := strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(m[2], ""))), " ")
		period := quarter.FindStringSubmatch(name)
		if period == nil {
			continue
		}
		address, err := u.Parse(html.UnescapeString(m[1]))
		if err != nil {
			return nil, fmt.Errorf("file %q: %w", m[1], err)
		}
		end := map[string]string{"1": "03-31", "2": "06-30", "3": "09-30", "4": "12-31"}[period[1]]
		span := period[1] + " квартал " + period[2] + " года"
		acts = append(acts, catalog.Listed{Address: address.String(), Signed: period[2] + "-" + end, Label: "за " + span, Title: "Обзор практики Верховного суда Татарстана за " + span})
	}
	if len(acts) == 0 {
		return nil, fmt.Errorf("no reviews at %s", u)
	}
	return acts, nil
}
