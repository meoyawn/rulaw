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

var insideArticle = regexp.MustCompile(`^((?:.*?_)?a\d[^_]*)_`)

// ReadPortal combines the portal's text and table of contents replies.
func ReadPortal(textJSON, contentsJSON []byte) (Document, error) {
	var text struct {
		HTML string `json:"redtext"`
	}
	if err := json.Unmarshal(textJSON, &text); err != nil {
		return Document{}, fmt.Errorf("text reply: %w", err)
	}
	var contents struct {
		Nodes []node `json:"data"`
	}
	if err := json.Unmarshal(contentsJSON, &contents); err != nil {
		return Document{}, fmt.Errorf("contents reply: %w", err)
	}
	if contents.Nodes == nil { // short decrees come without a table of contents
		return ReadHTML(text.HTML)
	}
	blocks, err := readBlocks(text.HTML)
	if err != nil {
		return Document{}, err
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
	headings, strays := map[int]node{}, map[int]node{}
	inside := map[string][]node{} // article id to its parts, points, notes
	for _, n := range contents.Nodes {
		if match := insideArticle.FindStringSubmatch(n.ID); match != nil {
			inside[match[1]] = append(inside[match[1]], n)
			continue
		}
		at, ok := position[n.First]
		if !ok {
			return Document{}, fmt.Errorf("contents entry %s (%s) starts at paragraph %s, which the text lacks", n.ID, n.Caption, n.First)
		}
		switch {
		case n.Unit == attachmentUnit:
			strays[at] = n
		case strings.HasPrefix(n.Caption, "$"), strings.HasPrefix(n.Caption, "*"):
			// A point outside articles: its number is in the text already.
		default:
			headings[at] = n
		}
	}

	var document Document
	var article node // around the current block
	labels := map[int]string{}
	for i, b := range blocks {
		out := Block{Text: b.text, Notes: b.notes, Row: b.row, Signature: i == signature}
		if i == signature {
			article = node{}
		}
		if n, ok := headings[i]; ok {
			out.Level, out.Row = min(n.Level+1, maxLevel), false
			if n.Unit == articleUnit {
				article = n
				clear(labels)
				for _, unit := range inside[n.ID] {
					if at, ok := position[unit.First]; ok && unit.Level == n.Level+1 {
						labels[at] = strings.ToLower(strings.TrimPrefix(captionText(unit.Caption), "$"))
					}
				}
			} else {
				article = node{}
				out.Text = captionText(n.Caption)
			}
		} else if n, ok := strays[i]; ok {
			if article.ID != "" {
				out.Label = strings.ToLower(captionText(n.Caption))
			} else {
				out.Level, out.Text, out.Row = min(n.Level+1, maxLevel), captionText(n.Caption), false
			}
		} else if article.ID != "" {
			out.Label = labels[i]
		}
		if out.Text != "" || len(out.Notes) > 0 || out.Label != "" || out.Signature {
			document.Blocks = append(document.Blocks, out)
		}
	}
	return document, nil
}

var (
	bareNumber = regexp.MustCompile(`^[\d.\-]*(?:[а-я]\))?[.);]*$`)
	repealNote = regexp.MustCompile(`(?i)(утратил|исключен)`)
)

// withRepealNote keeps the reason next to a unit left with only its number:
// "2. (Часть утратила силу - Федеральный закон …)".
func withRepealNote(b Block) string {
	if !bareNumber.MatchString(b.Text) {
		return b.Text
	}
	for _, note := range slices.Backward(b.Notes) {
		if repealNote.MatchString(note) {
			return b.Text + " " + note
		}
	}
	return b.Text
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

// Version changes whenever reading or Chunks produce different output, so that
// the builder processes unchanged redactions again.
const Version = 3
