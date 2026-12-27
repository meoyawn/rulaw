package paper

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/meoyawn/rulaw/internal/act"
)

// Shares of the page width or, for gaps, of the line height.
const (
	indent      = 0.02 // a paragraph starts this far from the left margin
	shortLine   = 0.07 // a paragraph ended if its line stops this far from the right margin
	columnGap   = 0.03 // words this far apart are cells of a table
	rightBlock  = 0.3  // addressees and approval stamps
	largeGap    = 1.7
	pageEdge    = 0.09 // page numbers stand here
	mostlyFull  = 0.55
	centerShift = 0.025
)

var (
	pageNumber = regexp.MustCompile(`^[-–— ]*\d{1,4}[-–— .]*$`)
	unitStart  = regexp.MustCompile(`^(?:(?i:статья|глава|раздел|приложение)\s+[\dIVX]|\d+(?:\.\d+)*[.)]\s|[а-я]\)\s|[-–—•]\s)`)
	numeroSign = regexp.MustCompile(`N[º°o]\s?|№\s?`)
	republic   = regexp.MustCompile(`(\d)\s?-\s?[3З][РP][TТ]`)
)

// Paragraphs joins lines of pages into paragraphs.
func Paragraphs(lines []Line) []act.Paragraph {
	known := vocabulary(lines)
	var all []act.Paragraph
	open := false // the last paragraph may continue
	for start := 0; start < len(lines); {
		end := start
		for end < len(lines) && lines[end].Page == lines[start].Page {
			end++
		}
		page := rows(lines[start:end])
		start = end
		if len(page) == 0 {
			continue
		}
		left, right := margins(page)
		for i, line := range page {
			lineEnd := line.X + line.Width
			centered := line.X > left+2*indent && lineEnd < right-2*indent && math.Abs(line.X+line.Width/2-(left+right)/2) < centerShift
			aside := line.X > left+rightBlock && !centered
			row := strings.Contains(line.Text, " | ")
			joins := open && !row && len(all) > 0
			if joins && unitStart.MatchString(line.Text) && line.X > left+indent {
				joins = false
			}
			if joins {
				last := all[len(all)-1]
				switch {
				case last.Centered || centered:
					joins = last.Centered && centered && i > 0 && gap(page[i-1], line) < largeGap
				case aside:
					joins = i > 0 && page[i-1].X > left+rightBlock && gap(page[i-1], line) < largeGap
				default:
					joins = line.X < left+indent && (i == 0 || gap(page[i-1], line) < 2*largeGap)
				}
			}
			if joins {
				last := &all[len(all)-1]
				last.Text = join(last.Text, line.Text, known)
			} else {
				all = append(all, act.Paragraph{Text: line.Text, Centered: centered, Row: row})
			}
			open = !row && (centered || aside || lineEnd > right-shortLine)
		}
	}
	for i := range all {
		all[i].Text = correct(all[i].Text)
	}
	return all
}

// rows orders a page from top to bottom, glues pieces of one line and drops page numbers.
func rows(lines []Line) []Line {
	lines = slices.Clone(lines)
	slices.SortStableFunc(lines, func(a, b Line) int { return cmp.Compare(a.Y+a.Height/2, b.Y+b.Height/2) })
	var out []Line
	for start := 0; start < len(lines); {
		end := start + 1
		for end < len(lines) && (lines[end].Y+lines[end].Height/2)-(lines[start].Y+lines[start].Height/2) < 0.45*min(lines[start].Height, lines[end].Height) {
			end++
		}
		pieces := lines[start:end]
		start = end
		slices.SortStableFunc(pieces, func(a, b Line) int { return cmp.Compare(a.X, b.X) })
		row := pieces[0]
		for _, p := range pieces[1:] {
			separator := " "
			if p.X-(row.X+row.Width) > columnGap {
				separator = " | "
			}
			row.Text = strings.TrimSpace(row.Text) + separator + strings.TrimSpace(p.Text)
			row.Width = max(row.X+row.Width, p.X+p.Width) - row.X
		}
		row.Text = strings.Join(strings.Fields(row.Text), " ")
		if row.Text == "" || pageNumber.MatchString(row.Text) && (row.Y < pageEdge || row.Y > 1-pageEdge) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func margins(page []Line) (left, right float64) {
	var starts, ends []float64
	for _, l := range page {
		if l.Width > mostlyFull {
			starts, ends = append(starts, l.X), append(ends, l.X+l.Width)
		}
	}
	if len(starts) == 0 {
		for _, l := range page {
			starts, ends = append(starts, l.X), append(ends, l.X+l.Width)
		}
		return slices.Min(starts), slices.Max(ends)
	}
	slices.Sort(starts)
	slices.Sort(ends)
	return starts[len(starts)/10], ends[len(ends)-1-len(ends)/10]
}

// gap is the distance between line tops in line heights.
func gap(above, below Line) float64 {
	return (below.Y - above.Y) / max(min(above.Height, below.Height), 0.008)
}

func vocabulary(lines []Line) map[string]bool {
	known := map[string]bool{}
	for _, l := range lines {
		for _, word := range strings.FieldsFunc(strings.ToLower(l.Text), func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) {
			known[word] = true
		}
	}
	return known
}

// join continues a paragraph; a word split between lines loses its hyphen
// unless the document writes it with one elsewhere.
func join(text, next string, known map[string]bool) string {
	first, _ := utf8.DecodeRuneInString(next)
	head, hyphenated := strings.CutSuffix(text, "-")
	if !hyphenated || !unicode.IsLower(first) || strings.HasSuffix(head, " ") {
		return text + " " + next
	}
	start := strings.LastIndexFunc(head, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) + 1
	tail := next
	if i := strings.IndexFunc(next, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }); i >= 0 {
		tail = next[:i]
	}
	whole := strings.ToLower(head[start:] + tail)
	if known[strings.ToLower(head[start:]+"-"+tail)] && !known[whole] {
		return text + next
	}
	return head + next
}

// correct repairs signs that text recognition confuses.
func correct(text string) string {
	return republic.ReplaceAllString(numeroSign.ReplaceAllString(text, "№ "), "$1-ЗРТ")
}
