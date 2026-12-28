package laws

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/sources"
)

// Amendment is an act published on its own whose changes the texts in the
// folder do not contain yet. The state bank applies them months later.
type Amendment struct {
	Number    string   `json:"number"`
	Published string   `json:"published"`
	Title     string   `json:"title"`
	Level     string   `json:"level"`
	Path      string   `json:"path"`
	Targets   []string `json:"targets"` // addresses of the acts it changes
	Key       string   `json:"key"`     // changes when the source changes the text
	Typed     bool     `json:"typed"`   // not recognised from a scan
}

// List is an official list of new acts.
type List struct {
	Address string
	Level   string
	Name    string // how such acts are called in file names
	// Folders hold the acts that such an act can change: a resolution of a
	// cabinet cannot change a law, even when it names one. Empty means all.
	Folders []string
	// Gazette means that such acts name the gazette right after every act they
	// change, and only after those.
	Gazette bool
	// Read opens the files of amending acts, because titles do not name all
	// acts that they change.
	Read bool
	// ReportNew mentions acts that are not in SOURCES.md.
	ReportNew bool
}

// Lists are the official publication lists to follow.
var Lists = []List{
	{Address: sources.ConstitutionalLaws, Level: catalog.Russia, Name: "Федеральный конституционный закон", Folders: []string{"Конституционные законы"}, Gazette: true, Read: true, ReportNew: true},
	{Address: sources.FederalLaws, Level: catalog.Russia, Name: "Федеральный закон", Folders: []string{codesFolder, "Федеральные законы"}, Gazette: true, Read: true, ReportNew: true},
	{Address: sources.Government, Level: catalog.Russia, Name: "Правительство РФ", Folders: []string{"Постановления Правительства"}},
	{Address: sources.Council, Level: catalog.Tatarstan, Name: "Закон Республики Татарстан", Folders: []string{"Законы", "Конституция и кодексы"}, Read: true, ReportNew: true},
	{Address: "https://pravo.tatarstan.ru/npa_kabmin/post", Level: catalog.Tatarstan, Name: "Кабинет Министров", Folders: []string{"Постановления и указы"}},
	{Address: "https://pravo.tatarstan.ru/kazan/duma", Level: catalog.Kazan, Name: "Казанская городская Дума", Folders: []string{"Городская Дума"}, ReportNew: true},
	{Address: "https://pravo.tatarstan.ru/kazan/ispolkom", Level: catalog.Kazan, Name: "Исполком Казани", Folders: []string{"Исполком и Мэр"}},
}

const (
	amendmentsFolder = "Свежие поправки"
	codesFolder      = "Кодексы"
	firstWindow      = 550 * 24 * time.Hour // how far the first run looks back
	overlap          = 30 * 24 * time.Hour  // later runs reread, publications come late
	signedBefore     = 120 * 24 * time.Hour // an act is published within this time
)

var (
	amending = regexp.MustCompile(`(?i)внесени[ие] изменени|утративш|приостановлени`)
	// Changes of maps, single plots and treaties do not touch any text.
	elsewhere = regexp.MustCompile(`(?i)^о ратификации|в части (?:изменения )?(?:границ|установления границ)|проект(?:а|у)? (?:планировки|межевания)|о переводе земельн`)
	// Yearly budgets change every month and have hundreds of scanned pages.
	budgets  = regexp.MustCompile(`(?i)о (?:федеральном )?бюджете .*на \d{4} год`)
	routine  = regexp.MustCompile(`(?i)бюджет|о переводе земельн|нормативов финансового обеспечения|коэффициента, отражающего|о ратификации|о денонсации|о прекращении действия|страховых тарифах|ожидаемом периоде|о плане работы|об установлении границ|публичных слушаний|протест|прогнозном плане|о назначении|об избрании|о присвоении|о награждении|об упразднении|о создании .*суд|об отчете|о протоколе`)
	refers   = regexp.MustCompile(`от\s+(\d{1,2}\s+[а-я]+\s+\d{4}|\d{2}\.\d{2}\.\d{4})\s*(?:года|г\.)?\s*(?:№|N)\s*([0-9А-ЯA-Zа-я/\x{2010}-\x{2013}-]*[0-9А-ЯA-Zа-я])`)
	changes  = regexp.MustCompile(`(?i)внести|следующ(?:ие|ее) изменени|утративш|приостановить`)
	gazette  = regexp.MustCompile(`(?i)собрани\p{L}+ законодательства|ведомост\p{L}+ съезда`)
	complete = regexp.MustCompile(`[.;:]\s*$`)
	letters  = regexp.MustCompile(`\p{L}`)
	// An act that is changed may itself be called "О внесении изменений в …".
	nested = regexp.MustCompile(`(?i)["«“„]\s*о внесении изменени`)
	quoted = regexp.MustCompile(`["«“„][^"»”“]*["»”“]`)
	// "в части первую и вторую Налогового кодекса"
	codeParts = regexp.MustCompile(`(?i)част\p{L}+((?:[\s,]+(?:и\s+)?(?:перв|втор|трет|четв)\p{L}+)+)\s+(\p{L}+)\s+кодекса`)
)

// applyPublications finds amendments that the texts lack, saves them next to
// the texts and marks the outdated ones.
func (f *Folder) applyPublications(ctx context.Context, entries []catalog.Entry, manifest *Manifest, report *Report) error {
	if manifest.Amendments == nil {
		manifest.Amendments = map[string]Amendment{}
	}
	if manifest.Scanned == nil {
		manifest.Scanned = map[string]string{}
	}
	bodies, err := f.bodies(*manifest)
	if err != nil {
		return err
	}
	problems := f.newCodes(ctx, entries, report)
	for _, list := range f.Lists {
		if err := f.follow(ctx, list, entries, bodies, manifest, report); err != nil {
			problems = errors.Join(problems, fmt.Errorf("%s: %w", list.Name, err))
		}
		if err := f.save(*manifest); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.Join(problems, f.mark(bodies, manifest, report))
}

// newCodes compares the list with the portal's official page of codes.
func (f *Folder) newCodes(ctx context.Context, entries []catalog.Entry, report *Report) error {
	codes, err := f.Source.Codes(ctx)
	if err != nil {
		return err
	}
	for _, e := range entries {
		official := false
		for hash := range codes {
			if strings.Contains(e.Addresses[0], "hash="+hash) {
				delete(codes, hash)
				official = true
				break
			}
		}
		if !official && strings.HasPrefix(e.Path, catalog.Russia+"/Кодексы/") {
			report.Unlisted = append(report.Unlisted, e.Path)
		}
	}
	for hash, title := range codes {
		report.New = append(report.New, "Кодекс, hash="+hash+": "+title)
	}
	return nil
}

func (f *Folder) follow(ctx context.Context, list List, entries []catalog.Entry, bodies map[string]string, manifest *Manifest, report *Report) error {
	since := f.Now().Add(-firstWindow).Format(time.DateOnly)
	if last, ok := manifest.Scanned[list.Name]; ok {
		day, err := time.Parse(time.DateOnly, last)
		if err != nil {
			return err
		}
		since = day.Add(-overlap).Format(time.DateOnly)
	}
	published, err := f.Source.PublishedSince(ctx, list.Address, since, f.Now().Format(time.DateOnly))
	if err != nil {
		return err
	}
	f.progress("%s: %d publications since %s", list.Name, len(published), since)

	acts := list.changeable(manifest.Acts)
	type result struct {
		read      bool
		amendment *Amendment // nil when it changes nothing here
	}
	results := make([]result, len(published))
	var requests errgroup.Group
	requests.SetLimit(perHost)
	for i, p := range published {
		if !amending.MatchString(p.Title) || elsewhere.MatchString(p.Title) {
			if list.ReportNew && !amending.MatchString(p.Title) && !routine.MatchString(p.Title) && !listed(entries, list.Level, p) {
				report.New = append(report.New, fmt.Sprintf("%s № %s, опубликован %s: %s", list.Name, p.Number, p.Date, p.Title))
			}
			continue
		}
		old, known := manifest.Amendments[p.Address]
		if known && (old.Typed || p.Hash == "") {
			continue
		}
		titled, namesakes := targetsIn(p.Title, acts), []string(nil)
		if len(titled) == 0 {
			namesakes = append(targetsByName(p.Title, acts), codesIn(p.Title, acts)...)
		}
		if !known && (!list.Read || budgets.MatchString(p.Title)) && len(pending(p, slices.Concat(titled, namesakes), bodies)) == 0 {
			continue
		}
		requests.Go(func() error {
			text, err := f.Source.Publication(ctx, p, old.Key)
			if err != nil {
				return fmt.Errorf("№ %s of %s: %w", p.Number, p.Date, err)
			}
			if text == nil {
				return nil
			}
			named, decided := list.changed(text.Document, acts)
			// Several laws may have one name, so the number decides, unless it
			// was recognised from a scan.
			if !decided || text.Scanned && (len(named) == 0 || !list.Gazette) {
				named = append(named, namesakes...)
			}
			named = append(named, titled...)
			slices.Sort(named)
			targets := pending(p, slices.Compact(named), bodies)
			results[i].read = true
			if len(targets) == 0 && (len(named) > 0 || !text.Scanned) {
				return nil
			}
			a := Amendment{
				Number: p.Number, Published: p.Date, Title: p.Title, Level: list.Level, Targets: targets, Key: text.Key, Typed: !text.Scanned,
				Path: path.Join(list.Level, amendmentsFolder, strings.ReplaceAll(p.Date+" "+list.Name+" № "+p.Number, "/", "-")+extension),
			}
			results[i].amendment = &a
			var names []string
			for _, target := range targets {
				names = append(names, manifest.Acts[target].Path)
			}
			head := header(Act{Topic: "поправки, которых ещё нет в основных текстах", Label: list.Name + " № " + p.Number + ", опубликован " + p.Date, Title: p.Title, Level: list.Level, Source: p.Address, Scanned: text.Scanned})
			head = strings.TrimSuffix(head, headerMark+"\n") + "меняет: " + cmp.Or(strings.Join(names, "; "), "в папке таких актов не нашлось") + "\n" + headerMark + "\n"
			return f.write(a.Path, head+text.Document.Markdown())
		})
	}
	err = requests.Wait()
	for i, r := range results { // even after an error: reading a scan again takes minutes
		address := published[i].Address
		if old, known := manifest.Amendments[address]; r.amendment != nil {
			manifest.Amendments[address] = *r.amendment
		} else if r.read && known {
			if err := f.remove(old.Path); err != nil {
				return err
			}
			delete(manifest.Amendments, address)
		}
	}
	if err != nil {
		return err
	}
	manifest.Scanned[list.Name] = f.Now().Format(time.DateOnly)
	return nil
}

// mark writes warnings into outdated texts and deletes amendments that all
// texts already contain. Those that change no text here stay for a while.
func (f *Folder) mark(bodies map[string]string, manifest *Manifest, report *Report) error {
	warnings := map[string][]string{}
	recent := f.Now().Add(-overlap).Format(time.DateOnly)
	for address, a := range manifest.Amendments {
		p := sources.Published{Date: a.Published, Number: a.Number}
		var left []string
		for _, target := range a.Targets {
			if _, ok := manifest.Acts[target]; ok && len(pending(p, []string{target}, bodies)) > 0 {
				left = append(left, target)
			}
		}
		if len(left) == 0 && (len(a.Targets) > 0 || a.Published < recent) {
			if err := f.remove(a.Path); err != nil {
				return err
			}
			delete(manifest.Amendments, address)
			continue
		}
		a.Targets = left
		manifest.Amendments[address] = a
		for _, target := range left {
			warnings[target] = append(warnings[target], a.Path)
		}
	}
	for address, a := range manifest.Acts {
		fresh := warnings[address]
		slices.Sort(fresh)
		if len(fresh) > 0 {
			report.Outdated = append(report.Outdated, a.Path)
		}
		if slices.Equal(fresh, a.Amendment) {
			continue
		}
		a.Amendment = fresh
		manifest.Acts[address] = a
		if err := f.refreshHeader(a); err != nil {
			return err
		}
	}
	slices.Sort(report.Outdated)
	return nil
}

// bodies reads the texts that can fall behind their amendments.
func (f *Folder) bodies(m Manifest) (map[string]string, error) {
	bodies := map[string]string{}
	for _, list := range f.Lists {
		for address, a := range list.changeable(m.Acts) {
			if _, ok := bodies[address]; ok {
				continue
			}
			content, err := os.ReadFile(f.file(a.Path))
			if err != nil {
				return nil, err
			}
			_, bodies[address] = splitHeader(string(content))
		}
	}
	return bodies, nil
}

// changeable leaves acts that acts from the list can change.
func (l List) changeable(acts map[string]Act) map[string]Act {
	left := map[string]Act{}
	for address, a := range acts {
		if a.Level == l.Level && (len(l.Folders) == 0 || slices.Contains(l.Folders, path.Base(path.Dir(a.Path)))) {
			left[address] = a
		}
	}
	return left
}

// targetsByName finds acts whose name stands in a title.
func targetsByName(title string, acts map[string]Act) (found []string) {
	if own := outer(title); amending.MatchString(own) { // else the whole title is in quotes
		title = own
	}
	words := stems(title)
	for address, a := range acts {
		name := stems(cmp.Or(a.Title, a.Topic))
		if len(name) > 1 && contains(words, name) {
			found = append(found, address)
		}
	}
	return found
}

// changed finds acts that the text of an amendment changes, and tells whether
// the text names them clearly.
func (l List) changed(d act.Document, acts map[string]Act) (found []string, decided bool) {
	broken := "" // a sentence that a page break has split; page numbers may stand in between
	for _, b := range d.Blocks {
		rest, own := broken+b.Text, len(broken) // own is where this paragraph starts
		cited := false
		for l.Gazette {
			at := gazette.FindStringIndex(rest)
			if at == nil {
				break
			}
			before := rest[:at[0]]
			if own < at[0] && refers.MatchString(rest[own:at[0]]) {
				before = rest[own:at[0]]
			}
			codes := codesIn(before, acts)
			found = append(append(found, codes...), targetsIn(before, acts)...)
			decided = decided || len(codes) > 0 || refers.MatchString(before)
			rest, own, cited = rest[at[1]:], 0, true
		}
		if cited || b.Level > 0 || complete.MatchString(b.Text) {
			broken = ""
		} else if letters.MatchString(b.Text) {
			broken += b.Text + " "
		}
		if !l.Gazette && changes.MatchString(b.Text) {
			found = append(found, targetsIn(b.Text, acts)...)
			decided = decided || refers.MatchString(b.Text)
		}
	}
	return found, decided
}

// codesIn finds codes, which are cited without a number: "в статью 5 части
// второй Налогового кодекса Российской Федерации". A code in quotes belongs to
// the name of another law, "О введении в действие Земельного кодекса".
func codesIn(text string, acts map[string]Act) (found []string) {
	text = quoted.ReplaceAllString(outer(text), " ")
	text = strings.ReplaceAll(strings.Join(strings.Fields(text), " "), " Российской Федерации", "")
	words := stems(text)
	for address, a := range acts {
		if path.Base(path.Dir(a.Path)) != codesFolder {
			continue
		}
		name, part, _ := strings.Cut(a.Topic, ", часть ")
		if contains(words, stems(name)) && namesPart(text, name, part) {
			found = append(found, address)
		}
	}
	return found
}

// namesPart tells whether a text means this part of a code. Without any part
// it means all of them.
func namesPart(text, code, part string) bool {
	other := false
	for _, match := range codeParts.FindAllStringSubmatch(text, -1) {
		if part == "" || !contains(stems(code), stems(match[2])) {
			continue
		}
		if contains(stems(match[1]), stems(part)) {
			return true
		}
		other = true
	}
	return !other
}

// outer drops the name of an amending act that is itself changed.
func outer(text string) string {
	if at := nested.FindStringIndex(text); at != nil {
		return text[:at[0]]
	}
	return text
}

// targetsIn finds acts by "от 18.10.2006 № 4-12".
func targetsIn(text string, acts map[string]Act) (found []string) {
	for _, match := range refers.FindAllStringSubmatch(text, -1) {
		date, number := latestDate(match[1]), plainNumber(match[2])
		for address, a := range acts {
			if a.Signed == date && plainNumber(a.Number) == number && !slices.Contains(found, address) {
				found = append(found, address)
			}
		}
	}
	return found
}

// pending leaves acts whose text does not mention the publication.
func pending(p sources.Published, addresses []string, bodies map[string]string) (left []string) {
	published, err := time.Parse(time.DateOnly, p.Date)
	if err != nil {
		return addresses
	}
	from, to := published.Add(-signedBefore).Format(time.DateOnly), p.Date
	for _, address := range addresses {
		if !mentions(bodies[address], p.Number, from, to) {
			left = append(left, address)
		}
	}
	return left
}

// mentions tells whether a text names an act signed between two dates.
func mentions(text, number, from, to string) bool {
	for _, match := range refers.FindAllStringSubmatch(text, -1) {
		if date := latestDate(match[1]); plainNumber(match[2]) == plainNumber(number) && date >= from && date <= to {
			return true
		}
	}
	return false
}

func listed(entries []catalog.Entry, level string, p sources.Published) bool {
	published, err := time.Parse(time.DateOnly, p.Date)
	if err != nil {
		return false
	}
	from := published.Add(-signedBefore).Format(time.DateOnly)
	return slices.ContainsFunc(entries, func(e catalog.Entry) bool {
		return e.Level == level && plainNumber(e.Number) == plainNumber(p.Number) && e.Signed >= from && e.Signed <= p.Date
	})
}

var lookalikes = strings.NewReplacer("A", "А", "B", "В", "C", "С", "E", "Е", "H", "Н", "K", "К", "M", "М", "O", "О", "P", "Р", "T", "Т", "X", "Х", " ", "", "\u2010", "-", "\u2011", "-", "\u2012", "-", "\u2013", "-")

func plainNumber(number string) string { return lookalikes.Replace(strings.ToUpper(number)) }

var words = regexp.MustCompile(`\p{L}{3,}`)

// stems cuts endings, so that cases do not matter.
func stems(text string) (all []string) {
	for _, word := range words.FindAllString(strings.ToLower(strings.ReplaceAll(text, "ё", "е")), -1) {
		runes := []rune(word)
		all = append(all, string(runes[:min(len(runes), max(3, len(runes)-3))]))
	}
	return all
}

// contains tells whether name stands inside text without a break.
func contains(text, name []string) bool {
	for i := 0; i+len(name) <= len(text); i++ {
		if slices.EqualFunc(text[i:i+len(name)], name, func(a, b string) bool {
			return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
		}) {
			return true
		}
	}
	return false
}
