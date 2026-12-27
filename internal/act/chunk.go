package act

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	targetChunk = 1200 // characters; neighbours are merged up to this size
	maxChunk    = 2000 // characters; longer parts are split
	maxLeadIn   = 400  // longest opening paragraph repeated in continuations
)

// Chunk is a searchable fragment of one article.
type Chunk struct {
	From, To string // labels of the first and last parts inside
	Text     string
}

// Chunks splits an article along its own parts, so that a fragment never
// starts in the middle of a rule without the words that introduce it.
func (a Article) Chunks() []Chunk {
	if a.Repealed {
		return nil
	}
	var chunks []Chunk
	var open *Chunk
	size := 0
	flush := func() {
		if open != nil {
			chunks = append(chunks, *open)
			open, size = nil, 0
		}
	}
	for _, part := range a.Parts {
		var live []string
		for _, p := range part.Paragraphs {
			if !(repealNote.MatchString(p) && bareNumber.MatchString(strings.TrimSpace(p[:max(0, strings.Index(p, "("))]))) {
				live = append(live, p)
			}
		}
		if len(live) == 0 {
			continue
		}
		text := strings.Join(live, "\n")
		length := utf8.RuneCountInString(text)
		if open != nil && size+length > targetChunk {
			flush()
		}
		if length > maxChunk {
			for _, piece := range splitPart(live) {
				chunks = append(chunks, Chunk{part.Label, part.Label, piece})
			}
			continue
		}
		if open == nil {
			open = &Chunk{From: part.Label, Text: text}
		} else {
			open.Text += "\n" + text
		}
		open.To = part.Label
		size += length
	}
	flush()
	return chunks
}

func splitPart(paragraphs []string) []string {
	leadIn := ""
	if first := paragraphs[0]; strings.HasSuffix(first, ":") && utf8.RuneCountInString(first) <= maxLeadIn {
		leadIn = first
	}
	var pieces, open []string
	size := 0
	flush := func() {
		if len(open) > 0 {
			pieces = append(pieces, strings.Join(open, "\n"))
			open, size = nil, 0
		}
	}
	for _, paragraph := range paragraphs {
		for _, p := range splitParagraph(paragraph) {
			length := utf8.RuneCountInString(p)
			if size > 0 && size+length > targetChunk {
				flush()
				if leadIn != "" {
					open, size = []string{leadIn}, utf8.RuneCountInString(leadIn)
				}
			}
			open = append(open, p)
			size += length
		}
	}
	flush()
	return pieces
}

// splitParagraph cuts an oversized paragraph at sentence ends, then at spaces.
func splitParagraph(p string) []string {
	var pieces []string
	runes := []rune(p)
	for len(runes) > maxChunk {
		cut := 0
		for i := maxChunk - 1; i > maxChunk/2; i-- {
			if runes[i] == ' ' && strings.ContainsRune(".;", runes[i-1]) {
				cut = i
				break
			}
		}
		for i := maxChunk - 1; cut == 0 && i > 0; i-- {
			if unicode.IsSpace(runes[i]) {
				cut = i
			}
		}
		if cut == 0 {
			cut = maxChunk
		}
		pieces = append(pieces, strings.TrimSpace(string(runes[:cut])))
		runes = runes[cut:]
	}
	return append(pieces, strings.TrimSpace(string(runes)))
}

// Header names the article for embedding and search: the act, the chapter with
// anything below it, the article. Outer sections would only add tokens.
func (a Article) Header(document string) string {
	from := max(0, len(a.Path)-1)
	for i, p := range a.Path {
		if strings.HasPrefix(strings.ToLower(p), "глава") {
			from = i
		}
	}
	lines := []string{document}
	for _, p := range a.Path[from:] {
		lines = append(lines, sentenceCase(p))
	}
	return strings.Join(lines, ". ") + "\nСтатья " + a.Number + ". " + a.Title
}

// sentenceCase calms headings set in capitals, which tokenizers split badly.
func sentenceCase(s string) string {
	upper, letters := 0, 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if upper*2 < letters {
		return s
	}
	words := strings.Fields(strings.ToLower(s))
	start := true
	for i, w := range words {
		if start || w == "российской" && i+1 < len(words) && strings.HasPrefix(words[i+1], "федерации") {
			r, size := utf8.DecodeRuneInString(w)
			words[i] = string(unicode.ToUpper(r)) + w[size:]
		}
		if strings.HasPrefix(w, "федерации") && i > 0 && words[i-1] == "Российской" {
			words[i] = "Ф" + strings.TrimPrefix(w, "ф")
		}
		start = strings.HasSuffix(w, ".")
	}
	return strings.Join(words, " ")
}
