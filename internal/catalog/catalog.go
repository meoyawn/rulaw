// Package catalog reads the list of legal acts from SOURCES.md.
//
// Every line "- **topic:** [number and date](address) title" is one act. When
// a line has several addresses, all of them hold the same act and the freshest
// text wins. The next line "  - Правки: [№ 6-12 от 18.12.2026](address), …"
// lists amendments that were published on their own. Tables, prose and lines
// in italics are for people and are skipped.
package catalog

import (
	"cmp"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Entry is one act to keep.
type Entry struct {
	Topic     string   // what the act is about, in a few words
	Label     string   // "№ 218-ФЗ от 13.07.2015"; empty when the list has none
	Title     string   // official title, may be shortened
	Number    string   // "218-ФЗ"; empty when the list has none
	Signed    string   // date of the act, YYYY-MM-DD; may be empty
	Level     string   // one of the levels below
	Path      string   // file inside the laws folder, without extension
	Addresses []string // the first one is the main source
	Changes   []Change // published amendments, the oldest first
}

// Change is an amendment that the text of an act may lack.
type Change struct {
	Label   string // "№ 6-12 от 18.12.2026"
	Number  string
	Signed  string
	Address string
}

// Levels of law, from the widest to the most local.
const (
	Russia    = "Россия"
	Tatarstan = "Татарстан"
	Kazan     = "Казань"
)

var (
	heading = regexp.MustCompile(`^(#{2,3}) (.+)$`)
	group   = regexp.MustCompile(`^\*\*(.+)\*\*$`)
	item    = regexp.MustCompile(`^- \*\*(.+?):\*\* (.*)$`)
	changes = regexp.MustCompile(`^\s+- Правки: (.*)$`)
	link    = regexp.MustCompile(`\[([^\]]*)\]\((https?://[^)\s]+)\)`)
	year    = regexp.MustCompile(`^\d{4}$`)
	fullDay = regexp.MustCompile(`(\d{2})\.(\d{2})\.(\d{4})`)
	day     = regexp.MustCompile(`(\d{2})\.(\d{2})$`)
	number  = regexp.MustCompile(`(?:№\s*([^\s,\]]+)|(\d+-Ф(?:К)?З))`)
)

// Parse lists acts in the order of the document. An act met twice keeps the
// place and wording of the appendix, which is more complete than a topic.
func Parse(markdown string) ([]Entry, error) {
	var entries []Entry
	byAddress := map[string]int{}
	paths := map[string]string{}
	section, subsection, inYear := "", "", ""
	last := -1 // the entry that a line of amendments belongs to
	for n, line := range strings.Split(markdown, "\n") {
		if match := heading.FindStringSubmatch(line); match != nil {
			section, subsection, inYear = match[2], "", ""
			continue
		}
		if match := group.FindStringSubmatch(line); match != nil {
			subsection = match[1]
			if inYear = ""; year.MatchString(subsection) {
				inYear = subsection
			}
			continue
		}
		if match := changes.FindStringSubmatch(line); match != nil {
			if last < 0 {
				return nil, fmt.Errorf("line %d: amendments without an act above them", n+1)
			}
			list, err := parseChanges(match[1])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", n+1, err)
			}
			entries[last].Changes = list
			continue
		}
		match := item.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		links := link.FindAllStringSubmatch(match[2], -1)
		if len(links) == 0 {
			continue
		}
		appendix := strings.HasPrefix(section, "Приложение")
		entry := Entry{Topic: match[1], Title: strings.Trim(link.ReplaceAllString(match[2], ""), " ,.;")}
		if label := links[0][1]; label != "открыть" {
			entry.Label = label
			if day.MatchString(label) && !fullDay.MatchString(label) && inYear != "" {
				entry.Label += "." + inYear
			}
		}
		entry.Number, entry.Signed = parseLabel(entry.Label)
		for _, l := range links {
			entry.Addresses = append(entry.Addresses, l[2])
		}
		if entry.Level = level(section, subsection); entry.Level == "" {
			return nil, fmt.Errorf("line %d: cannot tell the level of %q from section %q, %q", n+1, entry.Topic, section, subsection)
		}
		entry.Path = path.Join(entry.Level, folder(entry, section), fileName(entry))

		if i, known := byAddress[key(entry.Addresses[0])]; known {
			if appendix {
				delete(paths, entries[i].Path)
				entries[i] = entry
				paths[entry.Path] = entry.Addresses[0]
			}
			last = i
			continue
		}
		if other, taken := paths[entry.Path]; taken {
			return nil, fmt.Errorf("line %d: %s and %s would both be saved as %s", n+1, other, entry.Addresses[0], entry.Path)
		}
		paths[entry.Path] = entry.Addresses[0]
		for _, address := range entry.Addresses {
			byAddress[key(address)] = len(entries)
		}
		last = len(entries)
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no acts in %d bytes: want lines like \"- **topic:** [number](address) title\"", len(markdown))
	}
	return entries, nil
}

func parseLabel(label string) (num, signed string) {
	if match := fullDay.FindStringSubmatch(label); match != nil {
		signed = match[3] + "-" + match[2] + "-" + match[1]
	}
	if match := number.FindStringSubmatch(label); match != nil {
		num = cmp.Or(match[1], match[2])
	}
	return num, signed
}

func parseChanges(list string) ([]Change, error) {
	var all []Change
	for _, l := range link.FindAllStringSubmatch(list, -1) {
		c := Change{Label: l[1], Address: l[2]}
		if c.Number, c.Signed = parseLabel(c.Label); c.Number == "" || c.Signed == "" {
			return nil, fmt.Errorf("amendment %q: want \"№ 6-12 от 18.12.2026\"", c.Label)
		}
		all = append(all, c)
	}
	slices.SortStableFunc(all, func(a, b Change) int { return cmp.Compare(a.Signed, b.Signed) })
	return all, nil
}

func level(section, subsection string) string {
	switch {
	case strings.Contains(section, "Татарстан"), strings.HasPrefix(subsection, "Татарстан"):
		return Tatarstan
	case strings.Contains(section, "Казан"), strings.HasPrefix(subsection, "Казань"):
		return Kazan
	case strings.HasPrefix(section, "Приложение"), subsection == "Россия", subsection == "Верховный Суд":
		return Russia
	}
	return ""
}

func folder(e Entry, section string) string {
	text := e.Label + " " + e.Topic + " " + e.Title
	switch {
	case e.Level == Russia && strings.Contains(e.Topic, "Конституция"):
		return ""
	case strings.Contains(e.Addresses[0], "vsrf.ru"):
		return "Пленум Верховного Суда"
	case strings.Contains(section, "кодексы России"), e.Level == Russia && strings.Contains(e.Topic, " кодекс") && e.Label == "":
		return "Кодексы"
	case strings.Contains(e.Label, "ФКЗ"):
		return "Конституционные законы"
	case strings.HasPrefix(e.Label, "Постановление Правительства"):
		return "Постановления Правительства"
	case e.Level == Russia && (strings.Contains(e.Label, "ФЗ") || strings.HasPrefix(e.Label, "№")):
		return "Федеральные законы"
	case e.Level == Russia:
		return "Акты ведомств"
	case e.Level == Tatarstan && regexp.MustCompile(`(?i)конституция|кодекс республики`).MatchString(text):
		return "Конституция и кодексы"
	case e.Level == Tatarstan && (strings.Contains(e.Label, "ЗРТ") || strings.HasPrefix(e.Label, "№")):
		return "Законы"
	case e.Level == Tatarstan:
		return "Постановления и указы"
	case regexp.MustCompile(`(?i)исполком|мэр`).MatchString(e.Label):
		return "Исполком и Мэр"
	}
	return "Городская Дума"
}

// fileName starts with the date, so that a folder lists acts by age.
func fileName(e Entry) string {
	var parts []string
	if e.Signed != "" {
		parts = append(parts, e.Signed)
	}
	if e.Number != "" {
		parts = append(parts, "№ "+e.Number)
	}
	name := strings.Join(append(parts, e.Topic), " ")
	return strings.Join(strings.Fields(strings.NewReplacer("/", "-", ":", ",", "\"", "", "\\", "-").Replace(name)), " ")
}

var identifiers = []*regexp.Regexp{regexp.MustCompile(`hash=([0-9a-f]{64})`), regexp.MustCompile(`[?&]nd=(\d+)`)}

// key makes differently written addresses of one act equal.
func key(address string) string {
	for _, pattern := range identifiers {
		if match := pattern.FindStringSubmatch(address); match != nil {
			return match[1]
		}
	}
	if u, err := url.Parse(address); err == nil {
		return u.Host + u.Path + "#" + u.Fragment // an issue holds many acts
	}
	return address
}

// Sorted orders entries by level and path for the contents page.
func Sorted(entries []Entry) []Entry {
	rank := map[string]int{Russia: 0, Tatarstan: 1, Kazan: 2}
	return slices.SortedStableFunc(slices.Values(entries), func(a, b Entry) int {
		return cmp.Or(cmp.Compare(rank[a.Level], rank[b.Level]), cmp.Compare(a.Path, b.Path))
	})
}
