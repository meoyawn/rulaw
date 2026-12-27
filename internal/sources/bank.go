package sources

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/pravo"
)

const (
	bankPage   = 200 // larger pages take the bank longer than several small ones
	bankAtOnce = 2   // every page makes the bank sort the whole list again
	bankRepeal = "Утратил силу"
)

var (
	bankTotal = regexp.MustCompile(`top\.listSize = (\d+)`)
	bankState = regexp.MustCompile(`(?s)^\s*(.*?)\s*</span>`)
	bankName  = regexp.MustCompile(`(?s)[?&]nd=(\d+)[^>]*>\s*(.*?)\s*</a>.*?</div>\s*<span class="bold">(.*?)</span>`)
	bankLabel = regexp.MustCompile(`^(.+) от (\d{2})\.(\d{2})\.(\d{4}) № (\S+)`)
)

// bankList reads search results of the state bank of legal acts. The bank
// marks repealed acts of regions. It does not do so for orders of ministries:
// № 925н, replaced in 2021, was still "in force" there in 2026.
func (c *Client) bankList(ctx context.Context, u *url.URL) ([]catalog.Listed, error) {
	slow := *c
	patient := *c.Web
	patient.Slow = true
	slow.Web = &patient
	page := func(number int) (rows []string, total int, _ error) {
		address := *u
		address.RawQuery = strings.Replace(u.RawQuery, "searchres=", "list_itself=", 1) + "&sort=7&lstsize=" + strconv.Itoa(bankPage) + "&start=" + strconv.Itoa(number*bankPage)
		content, err := slow.windows1251(ctx, address.String())
		if err != nil {
			return nil, 0, err
		}
		promised := bankTotal.FindStringSubmatch(content)
		if promised == nil {
			return nil, 0, fmt.Errorf("the bank gave no list at %s", address.String())
		}
		total, err = strconv.Atoi(promised[1])
		return strings.Split(content, `<span class="tiny_italic_bold">`)[1:], total, err
	}
	first, total, err := page(0)
	if err != nil {
		return nil, err
	}
	pages := make([][]string, max(1, (total+bankPage-1)/bankPage))
	pages[0] = first
	requests, ctx := errgroup.WithContext(ctx)
	requests.SetLimit(bankAtOnce)
	for i := 1; i < len(pages); i++ {
		requests.Go(func() (err error) {
			pages[i], _, err = page(i)
			return err
		})
	}
	if err := requests.Wait(); err != nil {
		return nil, err
	}
	rows := slices.Concat(pages...)
	met := map[string]bool{}
	var acts []catalog.Listed
	for _, row := range rows {
		state, name := bankState.FindStringSubmatch(row), bankName.FindStringSubmatch(row)
		if state == nil || name == nil {
			return nil, fmt.Errorf("a line without a state or a title in the bank's list %s: %.200q", u, row)
		}
		met[name[1]] = true
		label := bankLabel.FindStringSubmatch(clean(name[2]))
		if label == nil || clean(state[1]) == bankRepeal { // a few old acts have no number
			continue
		}
		a := pravo.Listed{Name: clean(name[3]), Kind: label[1], Signed: label[4] + "-" + label[3] + "-" + label[2], Number: label[5], Amended: strings.HasSuffix(clean(state[1]), "с изменениями")}
		if lastingRegional(a, c.Now().Year()) {
			acts = append(acts, catalog.Listed{Address: "http://pravo.gov.ru/proxy/ips/?docbody=&nd=" + name[1], Number: a.Number, Signed: a.Signed, Title: a.Name})
		}
	}
	if len(met) != total { // an incomplete list would send acts to the archive
		return nil, fmt.Errorf("the bank listed %d acts and promised %d at %s", len(met), total, u)
	}
	return acts, nil
}
