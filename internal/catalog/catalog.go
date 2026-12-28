// Package catalog reads the list of legal acts from SOURCES.md.
//
// The list mirrors the folder of texts: a heading "## Казань" is a level of
// law, "### Городская Дума" below it is a folder. Every line
// "- **topic:** [number and date](address) title" is one act. When a line has
// several addresses, all of them hold the same act and the freshest text wins.
// The next line "  - Правки: [№ 6-12 от 18.12.2026](address), …" lists
// amendments that were published on their own.
//
// A line "- **Подряд:** [name](address)" stands for every act of a kind: the
// program takes them from the list at the address, except the acts that have
// lines of their own. Lines in italics name acts that are not kept, so such a
// list does not bring them back. Tables, prose and years are for people.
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

// List is what the folder of texts must hold.
type List struct {
	Acts    []Entry
	Kinds   []Kind
	skipped map[string]bool // acts in italics
}

// Kind is a place in the folder for every act of an official list.
type Kind struct {
	Level   string
	Folder  string
	Address string
}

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
	Official  bool     // comes from an official list and has no line of its own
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
	item    = regexp.MustCompile(`^- \*\*(.+?):\*\* (.*)$`)
	skipped = regexp.MustCompile(`^- \*[^*]`)
	changes = regexp.MustCompile(`^\s+- Правки: (.*)$`)
	link    = regexp.MustCompile(`\[([^\]]*)\]\((https?://[^)\s]+)\)`)
	fullDay = regexp.MustCompile(`(\d{2})\.(\d{2})\.(\d{4})`)
	number  = regexp.MustCompile(`(?:№\s*([^\s,\]]+)|(\d+-Ф(?:К)?З))`)
)

const wholeKind = "Подряд"

// Parse lists acts in the order of the document.
func Parse(markdown string) (List, error) {
	list := List{skipped: map[string]bool{}}
	lines := map[string]int{} // where an address or a file was met first
	level, folder := "", ""
	last := -1 // the entry that a line of amendments belongs to
	for n, line := range strings.Split(markdown, "\n") {
		if match := heading.FindStringSubmatch(line); match != nil {
			if match[1] == "###" {
				folder = match[2]
			} else {
				level, folder = match[2], ""
			}
			continue
		}
		if match := changes.FindStringSubmatch(line); match != nil {
			if last < 0 {
				return List{}, fmt.Errorf("line %d: amendments without an act above them", n+1)
			}
			all, err := parseChanges(match[1])
			if err != nil {
				return List{}, fmt.Errorf("line %d: %w", n+1, err)
			}
			list.Acts[last].Changes = all
			continue
		}
		if skipped.MatchString(line) {
			for _, l := range link.FindAllStringSubmatch(line, -1) {
				list.skipped[key(l[2])] = true
				if num, signed := parseLabel(l[1]); num != "" && signed != "" {
					list.skipped[signature(num, signed)] = true
				}
			}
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
		if level != Russia && level != Tatarstan && level != Kazan {
			return List{}, fmt.Errorf("line %d: %q is under the heading %q, want %q, %q or %q", n+1, match[1], level, Russia, Tatarstan, Kazan)
		}
		if match[1] == wholeKind {
			if folder == "" {
				return List{}, fmt.Errorf("line %d: a list of acts needs a heading \"### folder\" above it", n+1)
			}
			list.Kinds = append(list.Kinds, Kind{Level: level, Folder: folder, Address: links[0][2]})
			continue
		}
		entry := Entry{Topic: match[1], Title: strings.Trim(link.ReplaceAllString(match[2], ""), " ,.;"), Level: level}
		if label := links[0][1]; label != "открыть" {
			entry.Label = label
		}
		entry.Number, entry.Signed = parseLabel(entry.Label)
		for _, l := range links {
			entry.Addresses = append(entry.Addresses, l[2])
		}
		entry.Path = path.Join(level, folder, fileName(entry))
		for _, id := range []string{key(entry.Addresses[0]), entry.Path} {
			if first, met := lines[id]; met {
				return List{}, fmt.Errorf("line %d: %q is already listed on line %d", n+1, entry.Path, first)
			}
			lines[id] = n + 1
		}
		last = len(list.Acts)
		list.Acts = append(list.Acts, entry)
	}
	if len(list.Acts) == 0 {
		return List{}, fmt.Errorf("no acts in %d bytes: want lines like \"- **topic:** [number](address) title\"", len(markdown))
	}
	return list, nil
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

// signature finds an act that two sources keep at different addresses.
func signature(number, signed string) string {
	return signed + " № " + strings.ToLower(number)
}

// Sorted orders entries by level and path for the contents page.
func Sorted(entries []Entry) []Entry {
	rank := map[string]int{Russia: 0, Tatarstan: 1, Kazan: 2}
	return slices.SortedStableFunc(slices.Values(entries), func(a, b Entry) int {
		return cmp.Or(cmp.Compare(rank[a.Level], rank[b.Level]), cmp.Compare(a.Path, b.Path))
	})
}
