// Package act turns a portal redaction into articles with clean text.
package act

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Act is one parsed redaction.
type Act struct {
	Articles []Article
}

// Article is one article in document order.
type Article struct {
	Number   string   // "158.1" for 158 with superscript 1
	Title    string   // without "Статья N."
	Path     []string // enclosing parts, sections, chapters, outermost first
	Repealed bool
	Parts    []Part
	Notes    []string // portal notes that affect how the text applies
}

// Part is a run of paragraphs belonging to one top-level unit of an article.
type Part struct {
	Label      string // "часть 1", "пункт 2.1", "примечания"; empty for plain text
	Paragraphs []string
}

// Text joins the article's paragraphs, without its heading.
func (a Article) Text() string {
	var lines []string
	for _, part := range a.Parts {
		lines = append(lines, part.Paragraphs...)
	}
	return strings.Join(lines, "\n")
}

// node is one entry of the portal's table of contents.
type node struct {
	ID      string `json:"id"`
	First   string `json:"np"`
	Last    string `json:"npe"`
	Caption string `json:"caption"`
	Unit    string `json:"unit"`
	Level   int    `json:"lvl"`
	State   int    `json:"state"`
}

// repealedState marks nodes whose text is only a note that they lost force.
const repealedState = 1

const (
	articleUnit    = "статья"
	attachmentUnit = "вложение" // "Примечание" of an article, sometimes filed under its chapter
)

var (
	articleID     = regexp.MustCompile(`(?:^|_)a(\d[^_]*)$`)
	insideArticle = regexp.MustCompile(`^((?:.*?_)?a\d[^_]*)_`)
)

// Parse combines the portal's text and table of contents replies.
func Parse(textJSON, contentsJSON []byte) (Act, error) {
	var text struct {
		HTML string `json:"redtext"`
	}
	if err := json.Unmarshal(textJSON, &text); err != nil {
		return Act{}, fmt.Errorf("text reply: %w", err)
	}
	var contents struct {
		Nodes []node `json:"data"`
	}
	if err := json.Unmarshal(contentsJSON, &contents); err != nil {
		return Act{}, fmt.Errorf("contents reply: %w", err)
	}
	blocks, err := readBlocks(text.HTML)
	if err != nil {
		return Act{}, err
	}
	position := make(map[string]int, len(blocks))
	signature := len(blocks) // "Президент Российской Федерации …" closes the last article
	for i, b := range blocks {
		if b.signature {
			signature = min(signature, i)
		}
		if b.id != "" {
			position[b.id] = i
		}
	}

	// The portal lists some entries out of order and files some articles past
	// their chapter, so nesting comes from positions in the text, not from ids.
	var headings, strays []node
	inside := map[string][]node{} // article id to its parts, points, notes
	for _, n := range contents.Nodes {
		if match := insideArticle.FindStringSubmatch(n.ID); match != nil {
			inside[match[1]] = append(inside[match[1]], n)
			continue
		}
		if _, ok := position[n.First]; !ok {
			return Act{}, fmt.Errorf("contents entry %s (%s) starts at paragraph %s, which the text lacks", n.ID, n.Caption, n.First)
		}
		if n.Unit == attachmentUnit {
			strays = append(strays, n)
			continue
		}
		headings = append(headings, n)
	}
	slices.SortStableFunc(headings, func(a, b node) int { return position[a.First] - position[b.First] })

	result := Act{}
	var path []node // structural nodes open around the current heading
	for i, n := range headings {
		if n.Unit != articleUnit {
			for len(path) > 0 && path[len(path)-1].Level >= n.Level {
				path = path[:len(path)-1]
			}
			path = append(path, n)
			continue
		}
		end := len(blocks)
		if i+1 < len(headings) {
			end = position[headings[i+1].First]
		}
		if position[n.First] < signature {
			end = min(end, signature)
		}
		units := inside[n.ID]
		for _, stray := range strays {
			if at := position[stray.First]; at > position[n.First] && at < end {
				stray.Level = n.Level + 1
				units = append(units, stray)
			}
		}
		article, err := readArticle(n, units, path, blocks, position[n.First], end, position)
		if err != nil {
			return Act{}, err
		}
		result.Articles = append(result.Articles, article)
	}
	if len(result.Articles) == 0 {
		return Act{}, fmt.Errorf("no articles among %d contents entries", len(contents.Nodes))
	}
	return result, nil
}

func readArticle(n node, inside, path []node, blocks []block, begin, end int, position map[string]int) (Article, error) {
	match := articleID.FindStringSubmatch(n.ID)
	if match == nil {
		return Article{}, fmt.Errorf("article entry %q (%s) has no number in its id", n.ID, n.Caption)
	}
	article := Article{
		Number: strings.ReplaceAll(strings.ReplaceAll(match[1], "~", ""), ":", "."),
		Title:  articleTitle(blocks[begin].text),
	}
	for _, p := range path {
		article.Path = append(article.Path, captionText(p.Caption))
	}

	labels := map[int]string{}
	for _, unit := range inside {
		if unit.Level != n.Level+1 {
			continue
		}
		at, ok := position[unit.First]
		if !ok || at < begin || at >= end {
			return Article{}, fmt.Errorf("unit %s starts at %s, outside its article", unit.ID, unit.First)
		}
		labels[at] = strings.ToLower(strings.TrimPrefix(captionText(unit.Caption), "$"))
	}
	for i := begin; i < end; i++ {
		b := blocks[i]
		for _, note := range b.notes {
			if !isHistory(note) {
				article.Notes = append(article.Notes, note)
			}
		}
		if i == begin {
			continue
		}
		label, starts := labels[i]
		if starts || len(article.Parts) == 0 {
			article.Parts = append(article.Parts, Part{Label: label})
		}
		if b.text != "" {
			last := &article.Parts[len(article.Parts)-1]
			last.Paragraphs = append(last.Paragraphs, withRepealNote(b))
		}
	}
	kept := article.Parts[:0]
	for _, part := range article.Parts {
		if len(part.Paragraphs) > 0 {
			kept = append(kept, part)
		}
	}
	article.Parts = kept
	// The portal forgets to flag some repealed articles, but leaves no text in them.
	if article.Repealed = n.State == repealedState || len(kept) == 0; article.Repealed {
		article.Notes = nil
		for _, b := range blocks[begin:end] {
			article.Notes = append(article.Notes, b.notes...)
		}
	}
	return article, nil
}

var (
	bareNumber = regexp.MustCompile(`^[\d.\-]*(?:[а-я]\))?[.);]*$`)
	repealNote = regexp.MustCompile(`(?i)(утратил|исключен)`)
)

// withRepealNote keeps the reason next to a unit left with only its number:
// "2. (Часть утратила силу - Федеральный закон …)".
func withRepealNote(b block) string {
	if !bareNumber.MatchString(b.text) {
		return b.text
	}
	for _, note := range slices.Backward(b.notes) {
		if repealNote.MatchString(note) {
			return b.text + " " + note
		}
	}
	return b.text
}

var headingPrefix = regexp.MustCompile(`(?i)^статья\s+[\d.\-^]+\s*`)

func articleTitle(heading string) string {
	return strings.TrimSpace(strings.TrimLeft(headingPrefix.ReplaceAllString(heading, ""), ". "))
}

var (
	superscriptTag = regexp.MustCompile(`<sup>(.*?)</sup>`)
	anyTag         = regexp.MustCompile(`<[^>]*>`)
	spaces         = regexp.MustCompile(`\s+`)
)

func captionText(caption string) string {
	caption = superscriptTag.ReplaceAllString(caption, ".$1")
	return strings.TrimSpace(spaces.ReplaceAllString(anyTag.ReplaceAllString(caption, " "), " "))
}

var (
	// history matches notes that only say which law changed the wording.
	history = regexp.MustCompile(`(?i)^\W*(?:` +
		`в редакции|дополнение \S+\s*-|дополнение \S+ \S+\s*-|наименование в редакции|` +
		`(?:\S+\s){1,3}?в редакции|(?:\S+\s+){0,4}?(?:утратил[аои]?|исключен[аоы]?) |сноска исключена|` +
		`(?:абзац|часть|пункт|подпункт|позиция)?[.;:]?\s*$)`)
	pending = regexp.MustCompile(`(?i)\sс \d{2}\.\d{2}\.\d{4}|по условию|несоответстви|особенности`)
)

func isHistory(note string) bool {
	return !pending.MatchString(note) && history.MatchString(note)
}

// Version changes whenever Parse or Chunks produce different output, so that
// the builder processes unchanged redactions again.
const Version = 3
