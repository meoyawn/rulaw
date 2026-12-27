package act

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// block is one paragraph or table row of the document.
type block struct {
	id        string
	text      string
	notes     []string
	row       bool
	centered  bool
	signature bool
}

func readBlocks(source string) ([]block, error) {
	root, err := html.Parse(strings.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("parse text HTML: %w", err)
	}
	var blocks []block
	centered := centeredClasses(source)
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.DataAtom {
			case atom.Head, atom.Title, atom.Style, atom.Script, atom.Noscript, atom.Label, atom.Input:
				return
			case atom.Pre:
				var text strings.Builder
				collectChildren(n, &text, &text, false)
				blocks = append(blocks, readPreformatted(text.String())...)
				return
			case atom.P, atom.Li, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
				b := readBlock(n)
				b.centered = isCentered(n, centered)
				if b.id != "" || b.text != "" || len(b.notes) > 0 {
					blocks = append(blocks, b)
				}
				return
			case atom.Table:
				blocks = append(blocks, readTable(n)...)
				return
			}
		}
		if n.Type == html.TextNode && strings.TrimSpace(n.Data) != "" {
			blocks = append(blocks, block{text: tidy(n.Data)})
		}
		for child := range n.ChildNodes() {
			walk(child)
		}
	}
	walk(root)
	return blocks, nil
}

func readBlock(n *html.Node) block {
	var text, notes strings.Builder
	collect(n, &text, &notes, false)
	return block{
		id: attribute(n, "id"), text: tidy(text.String()), notes: splitNotes(notes.String()),
		signature: attribute(n, "class") == "Y",
	}
}

// collect separates the act's own words from the portal's notes.
func collect(n *html.Node, text, notes *strings.Builder, inNote bool) {
	out := text
	if inNote {
		out = notes
	}
	switch n.Type {
	case html.TextNode:
		out.WriteString(n.Data)
		return
	case html.ElementNode:
		switch n.DataAtom {
		case atom.Br:
			out.WriteString(" ")
			return
		case atom.Img:
			fmt.Fprintf(out, " [изображение: %s] ", attribute(n, "src"))
			return
		case atom.Sup:
			var inner strings.Builder
			collectChildren(n, &inner, &inner, false)
			out.WriteString(superscript(out.String(), inner.String()))
			return
		case atom.Span:
			switch attribute(n, "class") {
			case "mark", "markx":
				if !inNote {
					// Keep words on both sides of a removed note apart.
					text.WriteString(" ")
				}
				inNote = true
			case "W9":
				var inner strings.Builder
				collectChildren(n, &inner, &inner, false)
				out.WriteString(superscript(out.String(), inner.String()))
				return
			case "W8":
				var inner strings.Builder
				collectChildren(n, &inner, &inner, false)
				if s := strings.TrimSpace(inner.String()); s != "" {
					out.WriteString("_" + s)
				}
				return
			}
		}
	}
	collectChildren(n, text, notes, inNote)
}

func collectChildren(n *html.Node, text, notes *strings.Builder, inNote bool) {
	for child := range n.ChildNodes() {
		collect(child, text, notes, inNote)
	}
}

// superscript renders an index the way lawyers type it: 158.1, части первой.1,
// главы V.7. Powers and units keep a caret: кг/м^3, 10^-3.
func superscript(before, index string) string {
	index = strings.TrimSpace(index)
	if index == "" {
		return ""
	}
	numeric := index[0] >= '0' && index[0] <= '9'
	word := before[strings.LastIndexFunc(before, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })+1:]
	if !numeric || word == "" || word == "м" || word == "см" || word == "км" {
		return "^" + index
	}
	return "." + index
}

func readTable(table *html.Node) []block {
	var blocks []block
	type span struct {
		text string
		rows int
	}
	open := map[int]*span{} // cells that continue from rows above, by column
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.DataAtom != atom.Tr {
			for child := range n.ChildNodes() {
				walk(child)
			}
			return
		}
		row := block{id: attribute(n, "id"), row: true}
		var cells []string
		column := 0
		continued := func() {
			for open[column] != nil {
				cell := open[column]
				cells = append(cells, cell.text)
				if cell.rows--; cell.rows == 0 {
					delete(open, column)
				}
				column++
			}
		}
		for child := range n.ChildNodes() {
			if child.DataAtom != atom.Td && child.DataAtom != atom.Th {
				continue
			}
			continued()
			var lines []string
			for _, b := range cellBlocks(child) {
				if b.text != "" {
					lines = append(lines, b.text)
				}
				row.notes = append(row.notes, b.notes...)
			}
			text := strings.Join(lines, " ")
			cells = append(cells, text)
			if rows := number(attribute(child, "rowspan")); rows > 1 {
				open[column] = &span{text, rows - 1}
			}
			column += max(1, number(attribute(child, "colspan")))
		}
		continued()
		if strings.TrimSpace(strings.Join(cells, "")) != "" {
			row.text = strings.TrimSpace(strings.Join(cells, " | "))
		}
		blocks = append(blocks, row)
	}
	walk(table)
	return blocks
}

func cellBlocks(cell *html.Node) []block {
	var blocks []block
	for child := range cell.ChildNodes() {
		if child.DataAtom == atom.P {
			blocks = append(blocks, readBlock(child))
			continue
		}
		var text, notes strings.Builder
		collect(child, &text, &notes, false)
		blocks = append(blocks, block{text: tidy(text.String()), notes: splitNotes(notes.String())})
	}
	return blocks
}

func number(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func attribute(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func tidy(s string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(strings.ReplaceAll(s, "\u00a0", " "), " "))
}

// splitNotes separates "(…) (…)" into notes and drops empty brackets.
func splitNotes(s string) []string {
	s = tidy(s)
	if s == "" {
		return nil
	}
	var notes []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			if depth == 0 {
				if head := strings.TrimSpace(s[start:i]); head != "" && len(notes) == 0 {
					notes = append(notes, head)
				}
				start = i
			}
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
			if depth == 0 {
				notes = append(notes, strings.TrimSpace(s[start:i+1]))
				start = i + 1
			}
		}
	}
	if rest := strings.TrimSpace(s[start:]); strings.Trim(rest, "().;:, ") != "" {
		notes = append(notes, rest)
	}
	return notes
}
