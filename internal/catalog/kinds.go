package catalog

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Listed is one act of an official list.
type Listed struct {
	Address string
	Number  string // may be empty
	Signed  string // YYYY-MM-DD
	Title   string
	Label   string // replaces the number and the date when they are not known
}

// Expand adds acts of a kind that have no line of their own.
func (l *List) Expand(kind Kind, acts []Listed) error {
	met := map[string]bool{}
	folder := path.Join(kind.Level, kind.Folder)
	for _, e := range l.Acts {
		if e.Number != "" && e.Signed != "" && path.Dir(e.Path) == folder {
			met[signature(e.Number, e.Signed)] = true
		}
		met[strings.ToLower(e.Path)] = true // file names differ by more than case
		for _, address := range e.Addresses {
			met[key(address)] = true
		}
	}
	for _, a := range acts {
		id, same := key(a.Address), signature(a.Number, a.Signed)
		if met[id] || l.skipped[id] || a.Number != "" && (met[same] || l.skipped[same]) {
			continue
		}
		if a.Signed == "" || a.Title == "" {
			return fmt.Errorf("an act without a date or a title in %s: %+v", kind.Address, a)
		}
		label := "от " + a.Signed[8:] + "." + a.Signed[5:7] + "." + a.Signed[:4]
		if a.Number != "" {
			label = "№ " + a.Number + " " + label
		}
		label = cmp.Or(a.Label, label)
		entry := Entry{Topic: Shorten(a.Title), Label: label, Title: a.Title, Number: a.Number, Signed: a.Signed, Level: kind.Level, Addresses: []string{a.Address}, Official: true}
		name := path.Join(folder, fileName(entry))
		entry.Path = name
		for n := 2; met[strings.ToLower(entry.Path)]; n++ {
			entry.Path = fmt.Sprintf("%s (%d)", name, n)
		}
		met[id], met[strings.ToLower(entry.Path)] = true, true
		l.Acts = append(l.Acts, entry)
	}
	return nil
}

// A file name has at most 255 bytes, a Cyrillic letter takes two of them, and
// the archive adds the date of a redaction.
const longestTopic = 80

var (
	lead   = regexp.MustCompile(`(?i)^(?:по делу о проверке конституционности|об утверждении)\s+`)
	common = strings.NewReplacer("Российской Федерации", "РФ", "Верховного Суда РФ", "ВС РФ", "\"", "", "«", "", "»", "")
)

// Shorten makes a file name out of an official title.
func Shorten(title string) string {
	short := strings.Join(strings.Fields(common.Replace(title)), " ")
	short = cmp.Or(lead.ReplaceAllString(short, ""), short)
	if utf8.RuneCountInString(short) > longestTopic {
		cut := string([]rune(short)[:longestTopic])
		if space := strings.LastIndexByte(cut, ' '); space > 0 {
			cut = cut[:space]
		}
		short = strings.TrimRight(cut, " ,.;:-–(") + "…"
	}
	first, size := utf8.DecodeRuneInString(short)
	return string(unicode.ToUpper(first)) + strings.TrimRight(short[size:], " .")
}
