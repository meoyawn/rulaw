package act

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Paragraph is a piece of a source that has no table of contents.
type Paragraph struct {
	Text      string
	Notes     []string
	Centered  bool // aligned to the center or marked as a heading
	Row       bool
	Signature bool
}

// ReadHTML reads a page of the state bank or a converted office file.
// Headings are recognized by their wording and alignment.
func ReadHTML(source string) (Document, error) {
	blocks, err := readBlocks(source)
	if err != nil {
		return Document{}, err
	}
	paragraphs := make([]Paragraph, 0, len(blocks))
	for _, b := range blocks {
		paragraphs = append(paragraphs, Paragraph{b.text, b.notes, b.centered, b.row, b.signature})
	}
	return Structure(paragraphs), nil
}

const ordinal = `(?:\d[\d.\-]*|[IVXLC]+(?:[.\-]\d+)*|(?i:перв|втор|трет|четв[её]рт|пят|шест|седьм|восьм|девят|десят)[а-яё]*)`

var (
	units = []struct {
		level   int
		pattern *regexp.Regexp
	}{
		{1, regexp.MustCompile(`^(?i:часть)\s+` + ordinal + `\.?(?:\s+\p{Lu}.*)?$`)},
		{1, regexp.MustCompile(`^(?:Приложение|ПРИЛОЖЕНИЕ|П р и л о ж е н и е)(?:\s*(?:№|N)?\s*[\dIVX][\d.]*)?(?:\s+(?:к|К)\s.*)?$`)},
		{2, regexp.MustCompile(`^(?i:раздел)\s+` + ordinal + `(?:[.:]?\s.*|\.?)$`)},
		{3, regexp.MustCompile(`^(?i:подраздел)\s+` + ordinal + `(?:[.:]?\s.*|\.?)$`)},
		{4, regexp.MustCompile(`^(?i:глава)\s+` + ordinal + `(?:[.:]?\s.*|\.?)$`)},
		{5, regexp.MustCompile(`^§\s*\d.*$`)},
	}
	article        = regexp.MustCompile(`^(?:Статья|СТАТЬЯ)\s+\d[\d.\-]*(?:\(\d+\))?(?:\s*\.|\s+\d\.|$|\s*\(|\s+["«\p{Lu}])`)
	articleBody    = regexp.MustCompile(`^((?:Статья|СТАТЬЯ)\s+\d[\d.\-]*(?:\(\d+\))?)\.?\s+(.{90,}[.;:])$`)
	numbered       = regexp.MustCompile(`^(?:[IVXLC]+|\d+(?:\.\d+)*)\.?\s+["«]?\p{Lu}`)
	attached       = regexp.MustCompile(`^(?i:положение|правила|порядок|перечень|регламент|методика|нормативы?|требования|состав|классификатор|список|программа|инструкция|устав|норм[ыа]|форма|генеральный план)(?:\s|$)`)
	onlyNumber     = regexp.MustCompile(`^(?i:раздел|подраздел|глава|часть|статья)\s+` + ordinal + `\.?$`)
	endsSentence   = regexp.MustCompile(`[.;:,]$`)
	manyHeadingLen = 300
	// Word keeps the target of a link as hidden text, converters show it.
	linkCode = regexp.MustCompile(`HYPERLINK\s+(?:\\[a-z]\s+)?(?:"[^"]*"|[a-z]+://\S+)(?:\s*\\[a-z]\s+"[^"]*")*\s?`)
)

// Structure finds headings among plain paragraphs.
func Structure(paragraphs []Paragraph) Document {
	var d Document
	signed := false
	for i := 0; i < len(paragraphs); i++ {
		p := paragraphs[i]
		p.Text = strings.TrimSpace(linkCode.ReplaceAllString(p.Text, ""))
		// Old laws put the whole article into the line of its number.
		if match := articleBody.FindStringSubmatch(p.Text); match != nil && !p.Centered && !p.Row {
			d.Blocks = append(d.Blocks, Block{Level: maxLevel, Text: match[1], Signature: p.Signature && !signed}, Block{Text: match[2], Notes: p.Notes})
			signed = signed || p.Signature
			continue
		}
		b := Block{Text: p.Text, Notes: p.Notes, Row: p.Row, Signature: p.Signature && !signed}
		signed = signed || p.Signature
		b.Level = headingLevel(p, i)
		// "Глава 1" and "Общие положения" often stand on separate lines.
		if b.Level > 0 && onlyNumber.MatchString(b.Text) {
			if next := i + 1; next < len(paragraphs) && continuesHeading(p, paragraphs[next]) {
				b.Text = strings.TrimRight(b.Text, ".") + ". " + paragraphs[next].Text
				b.Notes = append(b.Notes, paragraphs[next].Notes...)
				i = next
			}
		}
		if b.Text != "" || len(b.Notes) > 0 {
			d.Blocks = append(d.Blocks, b)
		}
	}
	return d
}

func headingLevel(p Paragraph, position int) int {
	length := utf8.RuneCountInString(p.Text)
	if p.Row || p.Text == "" {
		return 0
	}
	if article.MatchString(p.Text) {
		return maxLevel
	}
	if length > manyHeadingLen {
		return 0
	}
	for _, unit := range units {
		if unit.pattern.MatchString(p.Text) && (p.Centered || !endsSentence.MatchString(p.Text) || length < 60) {
			return unit.level
		}
	}
	if !p.Centered {
		return 0
	}
	if numbered.MatchString(p.Text) {
		return 5
	}
	if position > 5 && attached.MatchString(p.Text) {
		return 2
	}
	return 0
}

func continuesHeading(heading, next Paragraph) bool {
	if next.Row || next.Text == "" || headingLevel(next, 0) > 0 || utf8.RuneCountInString(next.Text) > manyHeadingLen {
		return false
	}
	if next.Centered {
		return true
	}
	first, _ := utf8.DecodeRuneInString(next.Text)
	return !article.MatchString(heading.Text) && unicode.IsUpper(first) && !endsSentence.MatchString(next.Text)
}

// readPreformatted reads fixed-width text: an indented line starts a
// paragraph, a line indented further is centered or set to the right.
func readPreformatted(source string) []block {
	const paragraphIndent, centerIndent = 3, 8
	var blocks []block
	var cells []string // of the table row being read
	joins := false     // the next line continues the last block
	flush := func() {
		row := make([]string, 0, len(cells))
		for _, cell := range cells {
			row = append(row, tidy(cell))
		}
		if strings.Join(row, "") != "" {
			blocks = append(blocks, block{text: strings.TrimSpace(strings.Join(row, " | ")), row: true})
		}
		cells = nil
	}
	for line := range strings.Lines(source) {
		line = strings.ReplaceAll(strings.TrimRight(line, "\r\n \u00a0"), "\u00a0", " ")
		text := strings.TrimLeft(line, " ")
		indent := utf8.RuneCountInString(line) - utf8.RuneCountInString(text)
		switch {
		case text == "":
			joins = false
			continue
		case strings.HasPrefix(text, "¦"), strings.HasPrefix(text, "│"):
			for i, cell := range strings.FieldsFunc(strings.Trim(text, "¦│"), func(r rune) bool { return r == '¦' || r == '│' }) {
				if i == len(cells) {
					cells = append(cells, "")
				}
				cells[i] += " " + cell
			}
			joins = false
			continue
		case strings.HasPrefix(text, "+-"), strings.HasPrefix(text, "L-"), strings.HasPrefix(text, "---"), strings.HasPrefix(text, "├"), strings.HasPrefix(text, "└"), strings.HasPrefix(text, "┌"):
			flush()
			joins = false
			continue
		}
		flush()
		text = tidy(text)
		centered := indent >= centerIndent
		if last := len(blocks) - 1; joins && (centered == blocks[last].centered || indent == 0) && (centered || indent < paragraphIndent) {
			blocks[last].text += " " + text
			continue
		}
		blocks = append(blocks, block{text: text, centered: centered})
		joins = true
	}
	flush()
	return blocks
}

var (
	centeredClass = regexp.MustCompile(`p\.(p\d+) \{[^}]*text-align: center`)
	centeredStyle = regexp.MustCompile(`text-align:\s*center`)
)

// centeredClasses finds the paragraph styles that textutil made for centered text.
func centeredClasses(source string) map[string]bool {
	classes := map[string]bool{"T": true, "C": true, "H": true, "Z": true} // of the state portal
	for _, match := range centeredClass.FindAllStringSubmatch(source, -1) {
		classes[match[1]] = true
	}
	return classes
}

func isCentered(n *html.Node, classes map[string]bool) bool {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return true
	}
	return classes[attribute(n, "class")] || attribute(n, "align") == "center" || centeredStyle.MatchString(attribute(n, "style"))
}
