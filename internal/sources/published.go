package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/pravo"
)

// Published is an entry of an official publication list.
type Published struct {
	Date    string // of publication, YYYY-MM-DD
	Number  string
	Title   string
	Address string // of the PDF
	Hash    string // of the act on actual.pravo.gov.ru; empty until the portal lists it
}

const (
	pageSize       = 50
	maxPages       = 60
	requestsAtOnce = 4
)

var (
	publishedDate   = regexp.MustCompile(`n-docs-highlight'>\s*(\d{2})\.(\d{2})\.(\d{4})`)
	publishedNumber = regexp.MustCompile(`(?s)n-docs-title-link'>\s*(?:<b>(.*?)</b>)?(.*?)</a>`)
	publishedFile   = regexp.MustCompile(`href="(/file/npa/[^"]+\.pdf)"`)
)

// Lists of the federal portal of official publication, by type of document.
const (
	portalList         = "http://publication.pravo.gov.ru/api/Documents?DocumentTypes="
	FederalLaws        = portalList + "82a8bf1c-3bc7-47ed-827f-7affd43a7f27"
	ConstitutionalLaws = portalList + "93273da3-3133-4acf-96c2-4adc1ae70e19"
	// Resolutions of the federal Government. Without the block the portal adds
	// those of all regions.
	Government = portalList + "fd5a8766-f6fd-4ac2-8fd9-66f414d314ac&block=government"
)

// kinds are the same types in the lists of actual.pravo.gov.ru.
var kinds = map[string]int{FederalLaws: 107, ConstitutionalLaws: 108, Government: 50}

// publication with a number is the official file of an act, usually a scan.
const publication = "http://publication.pravo.gov.ru/file/pdf?eoNumber="

// PublishedSince lists new acts of an official list from a date to today.
func (c *Client) PublishedSince(ctx context.Context, list, since, today string) ([]Published, error) {
	switch {
	case strings.HasPrefix(list, portalList):
		return c.federal(ctx, list, since)
	case list == Council:
		return c.councilLaws(ctx, since, today)
	}
	return c.scans(ctx, list, since)
}

// scans reads a section of pravo.tatarstan.ru, newest first. The site lists only
// the last 350 acts and then repeats them, older ones are found day by day.
func (c *Client) scans(ctx context.Context, section, since string) ([]Published, error) {
	var all []Published
	seen, oldest := map[string]bool{}, "9999"
	add := func(items []Published) (fresh, repeated bool) {
		repeated = len(items) > 0
		for _, p := range items {
			if seen[p.Address] {
				continue
			}
			seen[p.Address], repeated = true, false
			oldest = min(oldest, p.Date)
			if p.Date >= since {
				all, fresh = append(all, p), true
			}
		}
		return fresh, repeated
	}
	for first := 1; first <= maxPages; first += requestsAtOnce {
		var queries []string
		for page := first; page < first+requestsAtOnce; page++ {
			queries = append(queries, "page="+strconv.Itoa(page))
		}
		pages, err := c.scanPages(ctx, section, queries)
		if err != nil {
			return nil, err
		}
		for _, items := range pages {
			fresh, repeated := add(items)
			switch {
			case len(seen) == 0:
				return nil, fmt.Errorf("no publications at %s, its layout has changed", section)
			case repeated && oldest >= since:
				older, err := c.scanDays(ctx, section, since, oldest)
				add(older)
				return all, err
			case !fresh:
				return all, nil
			}
		}
	}
	return nil, fmt.Errorf("more than %d pages at %s since %s", maxPages, section, since)
}

// scanDays goes on from the day where the list stopped.
func (c *Client) scanDays(ctx context.Context, section, since, until string) (all []Published, _ error) {
	first, err := time.Parse(time.DateOnly, since)
	if err != nil {
		return nil, err
	}
	day, err := time.Parse(time.DateOnly, until)
	if err != nil {
		return nil, err
	}
	for !day.Before(first) {
		var queries []string
		for ; len(queries) < requestsAtOnce && !day.Before(first); day = day.AddDate(0, 0, -1) {
			queries = append(queries, "date="+day.Format(time.DateOnly))
		}
		days, err := c.scanPages(ctx, section, queries)
		if err != nil {
			return nil, err
		}
		for i, items := range days {
			all = append(all, items...)
			for page := 2; len(items) >= pageSize && page <= maxPages; page++ {
				more, err := c.scanPages(ctx, section, []string{queries[i] + "&page=" + strconv.Itoa(page)})
				if err != nil {
					return nil, err
				}
				if len(more[0]) == 0 || slices.Contains(items, more[0][0]) {
					break // the last page repeats
				}
				items = more[0]
				all = append(all, items...)
			}
		}
	}
	return all, nil
}

// scanPages reads several pages of a section at once.
func (c *Client) scanPages(ctx context.Context, section string, queries []string) ([][]Published, error) {
	base, err := url.Parse(section)
	if err != nil {
		return nil, err
	}
	pages := make([][]Published, len(queries))
	var requests errgroup.Group
	for i, query := range queries {
		requests.Go(func() error {
			address := *base
			address.RawQuery = query + "&limit=" + strconv.Itoa(pageSize)
			content, err := c.get(ctx, address.String())
			if err != nil {
				return err
			}
			for _, item := range strings.Split(string(content), "<div class='n-docs-item'>")[1:] {
				date, title, file := publishedDate.FindStringSubmatch(item), publishedNumber.FindStringSubmatch(item), publishedFile.FindStringSubmatch(item)
				if date == nil || title == nil || file == nil {
					continue
				}
				location, err := base.Parse(file[1])
				if err != nil {
					return err
				}
				pages[i] = append(pages[i], Published{date[3] + "-" + date[2] + "-" + date[1], clean(title[1]), strings.Trim(clean(title[2]), "| "), location.String(), ""})
			}
			return nil
		})
	}
	return pages, requests.Wait()
}

// Council is the State Council's list of Tatarstan laws. Unlike the scans of
// pravo.tatarstan.ru, it offers most of them as office files.
const Council = "https://gossov.tatarstan.ru/rus/documents/zakon"

var (
	councilName  = regexp.MustCompile(`(?s)class="law-name">\s*(\S+)\s+от\s+(\d{2})\.(\d{2})\.(\d{4})\s*</p>\s*<p>(.*?)</p>`)
	councilFiles = regexp.MustCompile(`href="(/file/gossov/docs/[^"]+\.(?:docx?|rtf|pdf))"`)
)

// councilLaws lists laws of Tatarstan signed since a date, month by month.
func (c *Client) councilLaws(ctx context.Context, since, today string) ([]Published, error) {
	const month = "2006-01"
	last, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return nil, err
	}
	first, err := time.Parse(time.DateOnly, since)
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(Council)
	if err != nil {
		return nil, err
	}
	var all []Published
	seen := map[string]bool{}
	for at := first.AddDate(0, 0, 1-first.Day()); !at.After(last); at = at.AddDate(0, 1, 0) {
		for page := 1; page <= maxPages; page++ {
			address := *base
			address.RawQuery = "month=" + at.Format(month) + "&page=" + strconv.Itoa(page)
			content, err := c.get(ctx, address.String())
			if err != nil {
				return nil, err
			}
			fresh := false
			for _, item := range strings.Split(string(content), `class="documents-page-item"`)[1:] {
				name, files := councilName.FindStringSubmatch(item), councilFiles.FindAllStringSubmatch(item, -1)
				if name == nil || len(files) == 0 {
					continue
				}
				best := files[0][1]
				for _, file := range files {
					if !strings.HasSuffix(file[1], ".pdf") {
						best = file[1]
						break
					}
				}
				location, err := base.Parse(best)
				if err != nil {
					return nil, err
				}
				p := Published{name[4] + "-" + name[3] + "-" + name[2], name[1], clean(name[5]), location.String(), ""}
				if seen[p.Address] {
					continue
				}
				seen[p.Address], fresh = true, true
				if p.Date >= since {
					all = append(all, p)
				}
			}
			if !fresh {
				break
			}
		}
	}
	if len(all) == 0 && last.Sub(first) > 100*24*time.Hour {
		return nil, fmt.Errorf("no laws at %s since %s, its layout has changed", Council, since)
	}
	return all, nil
}

// federal lists federal acts published since a date, newest first.
func (c *Client) federal(ctx context.Context, list, since string) ([]Published, error) {
	hashes, err := c.Portal.Recent(ctx, kinds[list])
	if err != nil {
		return nil, err
	}
	var all []Published
	for page := 1; page <= maxPages; page++ {
		content, err := c.get(ctx, list+"&PageSize=200&Index="+strconv.Itoa(page))
		if err != nil {
			return nil, err
		}
		var reply struct {
			Pages int `json:"pagesTotalCount"`
			Items []struct {
				ID     string `json:"eoNumber"`
				Date   string `json:"publishDateShort"`
				Number string `json:"number"`
				Name   string `json:"name"`
			} `json:"items"`
		}
		if err := json.Unmarshal(content, &reply); err != nil {
			return nil, fmt.Errorf("publication list: %w", err)
		}
		if len(reply.Items) == 0 {
			return nil, fmt.Errorf("the publication list is empty on page %d of %d", page, reply.Pages)
		}
		for _, item := range reply.Items {
			date := item.Date[:min(len(item.Date), len("2006-01-02"))]
			if date < since {
				return all, nil
			}
			all = append(all, Published{date, item.Number, strings.Trim(clean(item.Name), `"« »`), publication + item.ID, hashes[item.ID]})
		}
		if page >= reply.Pages {
			break
		}
	}
	return all, nil
}

// Publication returns the text of a published act: the portal's own one or,
// until it is ready, the official file, which is usually a scan.
func (c *Client) Publication(ctx context.Context, p Published, have string) (*Text, error) {
	if p.Hash == "" {
		return c.Load(ctx, p.Address, have)
	}
	original, err := c.Portal.Original(ctx, p.Hash)
	if err != nil {
		return nil, err
	}
	t, err := c.typed(ctx, original, have)
	if errors.Is(err, pravo.ErrNotTyped) {
		return c.Load(ctx, p.Address, have)
	}
	return t, err
}

// official reads the file of a publication, which never changes.
func (c *Client) official(ctx context.Context, u *url.URL, have string) (*Text, error) {
	if u.String() == have {
		return nil, nil
	}
	t, err := c.file(ctx, u, "")
	if err != nil {
		return nil, err
	}
	t.Key = u.String()
	return t, nil
}

// Codes returns the portal's official list of codes: hash to title.
func (c *Client) Codes(ctx context.Context) (map[string]string, error) { return c.Portal.Catalog(ctx) }

func clean(s string) string { return strings.Join(strings.Fields(html.UnescapeString(s)), " ") }
