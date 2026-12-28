package laws

import (
	"cmp"
	"os"
	"regexp"
	"strings"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/sources"
)

var (
	// "Утратило силу в части …" and "… за исключением …" do not match: such
	// an act is still in force. "Утратила" speaks about an article or a preamble.
	lostForce = regexp.MustCompile(`(?i)^\(?(?:утратило? силу(?: с (\d{1,2} [а-яё]+ \d{4}) (?:г\.|года))? - |признано утратившим силу постановлением )`)
	// The bank sometimes writes a sentence and breaks it between paragraphs.
	voided = regexp.MustCompile(`(?i)настоящ(?:ее|ий) (?:постановление|указ|решение|закон|распоряжение) признано? утратившим силу(?: с (\d{2}\.\d{2}\.\d{4}|\d{1,2} [а-яё]+ \d{4}))?`)
	// Below the title the same words speak about one point or article.
	title = regexp.MustCompile(`(?i)^(?:об? |статья |в целях |в соответствии |во исполнение )|постановля`)
)

// repealed tells why an act is no longer in force, or gives nothing. Official
// lists and the state of a redaction miss a part of such acts, while the note
// stands in the text itself. No text means that the one in the folder is still
// current.
func (f *Folder) repealed(text *sources.Text, old Act, known bool, today string) (string, error) {
	switch {
	case text != nil:
		return cmp.Or(text.State, repealNote(text.Document, today)), nil
	case !known || old.State != "":
		return old.State, nil
	}
	content, err := os.ReadFile(f.file(old.Path))
	if err != nil {
		return "", err
	}
	_, body := splitHeader(string(content))
	top := strings.SplitAfterN(body, "\n", 3*headBlocks)
	return repealNote(act.ParseMarkdown(strings.Join(top[:min(len(top), 3*headBlocks-1)], "")), today), nil
}

func repealNote(d act.Document, today string) string {
	var top []string
	above := true
	for _, b := range d.Blocks[:min(headBlocks, len(d.Blocks))] {
		text := strings.TrimSpace(b.Text + " " + strings.Join(b.Notes, " "))
		top = append(top, text)
		above = above && !title.MatchString(text)
		if note := lostForce.FindStringSubmatch(text); above && note != nil && latestDate(note[1]) <= today {
			return text
		}
	}
	if note := voided.FindStringSubmatch(strings.Join(top, " ")); note != nil && latestDate(note[1]) <= today {
		return note[0]
	}
	return ""
}
