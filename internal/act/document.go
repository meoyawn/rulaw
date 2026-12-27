package act

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Document is the full text of an act in reading order. Markdown and
// ParseMarkdown convert it to the text kept in the laws folder and back.
type Document struct {
	Blocks []Block
}

// Block is one heading, paragraph or table row.
type Block struct {
	Level     int      // 1 to 6 for headings, 0 for text
	Text      string   // cells of a table row are joined with " | "
	Notes     []string // the portal's notes about amendments and application
	Label     string   // unit of an article that starts here: "часть 1", "примечания"
	Row       bool
	Signature bool // the closing block starts here; attachments may follow it
}

var (
	articleHeading = regexp.MustCompile(`(?i)^статья\s+(\d[\d.\-]*(?:\(\d+\))?)`)
	tail           = regexp.MustCompile(`^(.*?)((?:(?:^| )\*[^*]+\*)*)(?: ?<!-- ([^>]*) -->)?$`)
	tailNote       = regexp.MustCompile(`\*([^*]+)\*`)
	special        = regexp.MustCompile(`^(?:[#|\\>]|---|[-+*] )`)
)

const (
	rule      = "---"
	maxLevel  = 6
	noteMark  = "*"
	escaped   = `\*`
	footnotes = "＊" // an asterisk inside a note would end it early
)

// Markdown renders the document. Every block takes one line, so that search by
// lines finds whole paragraphs.
func (d Document) Markdown() string {
	var out strings.Builder
	inTable := false
	for _, b := range d.Blocks {
		if b.Signature {
			out.WriteString("\n" + rule + "\n")
			inTable = false
		}
		line := strings.ReplaceAll(b.Text, noteMark, escaped)
		for _, note := range b.Notes {
			line += " " + noteMark + strings.ReplaceAll(note, noteMark, footnotes) + noteMark
		}
		if b.Label != "" {
			line += " <!-- " + b.Label + " -->"
		}
		line = strings.TrimPrefix(line, " ")
		switch {
		case b.Level > 0:
			line = strings.Repeat("#", b.Level) + " " + line
		case b.Row:
			line = "| " + line + " |"
		case special.MatchString(b.Text):
			line = `\` + line
		}
		if !b.Row || !inTable {
			out.WriteString("\n")
		}
		out.WriteString(line + "\n")
		if b.Row && !inTable {
			out.WriteString("|" + strings.Repeat(" --- |", 1+strings.Count(b.Text, " | ")) + "\n")
		}
		inTable = b.Row
	}
	return strings.TrimPrefix(out.String(), "\n")
}

// ParseMarkdown reads the output of Markdown, without front matter.
func ParseMarkdown(source string) Document {
	var d Document
	signature, inTable := false, false
	for line := range strings.Lines(source) {
		line = strings.TrimSuffix(line, "\n")
		if line == "" {
			inTable = false
			continue
		}
		if line == rule {
			signature = true
			continue
		}
		b := Block{Signature: signature}
		signature = false
		body := line
		switch {
		case strings.HasPrefix(line, "#"):
			b.Level = strings.IndexFunc(line, func(r rune) bool { return r != '#' })
			body = strings.TrimPrefix(line[b.Level:], " ")
		case strings.HasPrefix(line, "| "):
			if inTable && strings.Trim(line, "| -") == "" && strings.Contains(line, " --- |") {
				continue
			}
			b.Row, inTable = true, true
			body = strings.TrimSuffix(strings.TrimPrefix(line, "| "), " |")
		case strings.HasPrefix(line, `\`):
			body = line[1:]
		}
		parts := tail.FindStringSubmatch(body)
		b.Text, b.Label = strings.ReplaceAll(parts[1], escaped, noteMark), parts[3]
		for _, note := range tailNote.FindAllStringSubmatch(parts[2], -1) {
			b.Notes = append(b.Notes, strings.ReplaceAll(note[1], footnotes, noteMark))
		}
		d.Blocks = append(d.Blocks, b)
	}
	return d
}

// Act picks the articles with the headings around them.
func (d Document) Act() (Act, error) {
	var result Act
	var path []Block
	signature := slices.IndexFunc(d.Blocks, func(b Block) bool { return b.Signature })
	for i := 0; i < len(d.Blocks); i++ {
		b := d.Blocks[i]
		if b.Level == 0 {
			continue
		}
		number := articleHeading.FindStringSubmatch(b.Text)
		if number == nil {
			for len(path) > 0 && path[len(path)-1].Level >= b.Level {
				path = path[:len(path)-1]
			}
			path = append(path, b)
			continue
		}
		end := i + 1
		for end < len(d.Blocks) && d.Blocks[end].Level == 0 && end != signature {
			end++
		}
		article := newArticle(articleNumber(number[1]), d.Blocks[i:end])
		for _, p := range path {
			article.Path = append(article.Path, p.Text)
		}
		result.Articles = append(result.Articles, article)
	}
	if len(result.Articles) == 0 {
		return Act{}, fmt.Errorf("no articles among %d blocks", len(d.Blocks))
	}
	return result, nil
}

// articleNumber writes an index the usual way: 9(1) and 9.1. are 9.1.
func articleNumber(heading string) string {
	return strings.TrimRight(strings.NewReplacer(".(", ".", "(", ".", ")", "").Replace(heading), ".-")
}

func newArticle(number string, blocks []Block) Article {
	article := Article{Number: number, Title: articleTitle(blocks[0].Text)}
	for i, b := range blocks {
		for _, note := range b.Notes {
			if !isHistory(note) {
				article.Notes = append(article.Notes, note)
			}
		}
		if i == 0 {
			continue
		}
		if b.Label != "" || len(article.Parts) == 0 {
			article.Parts = append(article.Parts, Part{Label: b.Label})
		}
		if b.Text != "" {
			last := &article.Parts[len(article.Parts)-1]
			last.Paragraphs = append(last.Paragraphs, withRepealNote(b))
		}
	}
	article.Parts = slices.DeleteFunc(article.Parts, func(p Part) bool { return len(p.Paragraphs) == 0 })
	// A repealed article keeps only notes.
	if article.Repealed = len(article.Parts) == 0; article.Repealed {
		article.Notes = nil
		for _, b := range blocks {
			article.Notes = append(article.Notes, b.Notes...)
		}
	}
	return article
}
