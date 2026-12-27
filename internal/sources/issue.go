package sources

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/meoyawn/rulaw/internal/paper"
)

var (
	// "Решение Казанской городской Думы", then "от 19.12.2022 №10-19" on a line
	// of its own. References inside a text go on after the number.
	issueHeading = regexp.MustCompile(`^(?:Решение|Постановление|Распоряжение)(?:\s|$)`)
	issueNumber  = regexp.MustCompile(`^(?:.*\s)?от\s*\d{2}\.\d{2}\.\d{4}\s*(?:г\.)?\s*№\s*([\p{L}\d/-]+)$`)
	issueMargin  = regexp.MustCompile(`^(?:\d+ )?(?:Сборник документов и правовых актов муниципального|Казан шәһәре муниципаль берәмлегене[ңн]|№ ?\d+ ?\(\d+\) ?(?:от ?)?\d+ \p{L}+ \d{4}|(?:Спецвыпуск )+(?:от ?)?\d+ \p{L}+ \d{4})`)
	// The same margin is sometimes torn: "№33", then "(465) 31 августа 2018 г."
	tornMargin = regexp.MustCompile(`^(?:\(\d+\) ?)?(?:от ?)?\d+ \p{L}+ \d{4} г\.$`)
	marginHead = regexp.MustCompile(`^(?:№ ?\d+|Спецвыпуск)$`)
)

const headingLines = 4 // a heading with a long name of the body takes up to this many lines

// issue reads one act out of an issue of the official collection of Kazan. Its
// address tells where the act stands: "….pdf#page=134&number=10-19". The
// issues have a text layer, while files of single acts on kzn.ru are scans.
func (c *Client) issue(ctx context.Context, u *url.URL, have string) (*Text, error) {
	place, err := url.ParseQuery(u.Fragment)
	if err != nil {
		return nil, fmt.Errorf("address %s: %w", u, err)
	}
	page, err := strconv.Atoi(place.Get("page"))
	number := place.Get("number")
	if err != nil || number == "" {
		return nil, fmt.Errorf("address %s: want #page=134&number=10-19 after the file", u)
	}
	t := &Text{Key: digest([]byte(u.String()))}
	if t.Key == have {
		return nil, nil // a printed issue does not change
	}
	file := *u
	file.Fragment = ""
	content, err := c.get(ctx, file.String())
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "rulaw-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	name := filepath.Join(dir, "issue.pdf")
	if err := os.WriteFile(name, content, 0o600); err != nil {
		return nil, err
	}
	lines, err := paper.ReadText(name, page)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", u, err)
	}
	if lines, err = oneAct(lines, page, number); err != nil {
		return nil, fmt.Errorf("read %s: %w", u, err)
	}
	if paper.Garbled(lines) {
		return nil, fmt.Errorf("the text layer of %s is garbled", u)
	}
	t.fill(lines)
	return t, nil
}

// oneAct cuts the act with a number, whose heading stands on the page, out of an issue.
func oneAct(lines []paper.Line, page int, number string) ([]paper.Line, error) {
	var body []paper.Line
	for _, line := range lines {
		line.Text = strings.Join(strings.Fields(line.Text), " ") // the layout has spaces of many widths
		if last := len(body) - 1; last >= 0 && marginHead.MatchString(body[last].Text) && tornMargin.MatchString(line.Text) {
			body = body[:last]
			continue
		}
		if !issueMargin.MatchString(line.Text) {
			body = append(body, line)
		}
	}
	start := -1
	for i := range body {
		found := headingNumber(body[i:])
		switch {
		case found == "":
		case start >= 0:
			return body[start:i], nil
		case found == number && body[i].Page == page-1:
			start = i
		}
	}
	if start < 0 {
		return nil, fmt.Errorf("no heading of the act № %s on page %d", number, page)
	}
	return body[start:], nil
}

// headingNumber returns the number of the act when its heading starts here.
func headingNumber(lines []paper.Line) string {
	if !issueHeading.MatchString(lines[0].Text) {
		return ""
	}
	for _, line := range lines[:min(len(lines), headingLines)] {
		if match := issueNumber.FindStringSubmatch(line.Text); match != nil {
			return match[1]
		}
	}
	return ""
}
