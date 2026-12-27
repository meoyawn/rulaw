package laws

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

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
}

// List is an official list of new acts.
type List struct {
	Address string
	Level   string
	Name    string // how such acts are called in file names
	// Folders hold the acts that such an act can change: a resolution of a
	// cabinet cannot change a law, even when it names one. Empty means all.
	Folders []string
	// Applied means that the source of the texts applies such acts in time, so
	// amendments are not looked for.
	Applied bool
	// Read opens the files of amending acts, because titles do not name all
	// acts that they change.
	Read bool
	// ReportNew mentions acts that are not in SOURCES.md.
	ReportNew bool
}

// Lists are the official publication lists to follow.
var Lists = []List{
	{Address: sources.FederalLaws, Level: catalog.Russia, Name: "Федеральный закон", Applied: true, ReportNew: true},
	{Address: sources.Government, Level: catalog.Russia, Name: "Правительство РФ", Folders: []string{"Постановления Правительства"}},
	{Address: sources.Council, Level: catalog.Tatarstan, Name: "Закон Республики Татарстан", Folders: []string{"Законы", "Конституция и кодексы"}, Read: true, ReportNew: true},
	{Address: "https://pravo.tatarstan.ru/npa_kabmin/post", Level: catalog.Tatarstan, Name: "Кабинет Министров", Folders: []string{"Постановления и указы"}},
	{Address: "https://pravo.tatarstan.ru/kazan/duma", Level: catalog.Kazan, Name: "Казанская городская Дума", Folders: []string{"Городская Дума"}, ReportNew: true},
	{Address: "https://pravo.tatarstan.ru/kazan/ispolkom", Level: catalog.Kazan, Name: "Исполком Казани", Folders: []string{"Исполком и Мэр"}},
}

const (
	amendmentsFolder = "Свежие поправки"
	firstWindow      = 550 * 24 * time.Hour // how far the first run looks back
	overlap          = 30 * 24 * time.Hour  // later runs reread, publications come late
	signedBefore     = 120 * 24 * time.Hour // an act is published within this time
)

var (
	amending = regexp.MustCompile(`(?i)внесени[ие] изменени|утративш|приостановлени`)
	// Changes of maps and single plots do not touch any text.
	mapsOnly = regexp.MustCompile(`(?i)в части (?:изменения )?(?:границ|установления границ)|проект(?:а|у)? (?:планировки|межевания)|о переводе земельн`)
	// Yearly budgets change every month and have hundreds of scanned pages.
	budgets = regexp.MustCompile(`(?i)о бюджете .*на \d{4} год`)
	routine = regexp.MustCompile(`(?i)бюджет|о переводе земельн|нормативов финансового обеспечения|коэффициента, отражающего|о ратификации|о денонсации|о прекращении действия|страховых тарифах|ожидаемом периоде|о плане работы|об установлении границ|публичных слушаний|протест|прогнозном плане|о назначении|об избрании|о присвоении|о награждении|об упразднении|о создании .*суд|об отчете|о протоколе`)
	refers  = regexp.MustCompile(`от\s+(\d{1,2}\s+[а-я]+\s+\d{4}|\d{2}\.\d{2}\.\d{4})\s*(?:года|г\.)?\s*(?:№|N)\s*([0-9А-ЯA-Zа-я/\x{2010}-\x{2013}-]*[0-9А-ЯA-Zа-я])`)
	changes = regexp.MustCompile(`(?i)внести|следующ(?:ие|ее) изменени|утративш|приостановить`)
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
	found := make([]*Amendment, len(published))
	var requests errgroup.Group
	requests.SetLimit(perHost)
	for i, p := range published {
		if !amending.MatchString(p.Title) || mapsOnly.MatchString(p.Title) {
			if list.ReportNew && !amending.MatchString(p.Title) && !routine.MatchString(p.Title) && !listed(entries, list.Level, p) {
				report.New = append(report.New, fmt.Sprintf("%s № %s, опубликован %s: %s", list.Name, p.Number, p.Date, p.Title))
			}
			continue
		}
		if _, known := manifest.Amendments[p.Address]; known || list.Applied {
			continue
		}
		named, namesakes := targetsIn(p.Title, acts), []string(nil)
		if len(named) == 0 {
			namesakes = targetsByName(p.Title, acts)
		}
		if (!list.Read || budgets.MatchString(p.Title)) && len(pending(p, slices.Concat(named, namesakes), bodies)) == 0 {
			continue
		}
		requests.Go(func() error {
			text, err := f.Source.Load(ctx, p.Address, "")
			if err != nil {
				return fmt.Errorf("№ %s of %s: %w", p.Number, p.Date, err)
			}
			numbered := false
			for _, b := range text.Document.Blocks {
				if changes.MatchString(b.Text) {
					numbered = numbered || refers.MatchString(b.Text)
					named = append(named, targetsIn(b.Text, acts)...)
				}
			}
			// Several laws may have one name, so the number decides, unless it
			// was recognised from a scan.
			if !numbered || text.Scanned {
				named = append(named, namesakes...)
			}
			slices.Sort(named)
			targets := pending(p, slices.Compact(named), bodies)
			if len(targets) == 0 {
				return nil
			}
			a := Amendment{
				Number: p.Number, Published: p.Date, Title: p.Title, Level: list.Level, Targets: targets,
				Path: path.Join(list.Level, amendmentsFolder, strings.ReplaceAll(p.Date+" "+list.Name+" № "+p.Number, "/", "-")+extension),
			}
			found[i] = &a
			var names []string
			for _, target := range targets {
				names = append(names, manifest.Acts[target].Path)
			}
			head := header(Act{Topic: "поправки, которых ещё нет в основных текстах", Label: list.Name + " № " + p.Number + ", опубликован " + p.Date, Title: p.Title, Level: list.Level, Source: p.Address, Scanned: text.Scanned})
			head = strings.TrimSuffix(head, headerMark+"\n") + "меняет: " + strings.Join(names, "; ") + "\n" + headerMark + "\n"
			return f.write(a.Path, head+text.Document.Markdown())
		})
	}
	if err := requests.Wait(); err != nil {
		return err
	}
	for i, a := range found {
		if a != nil {
			manifest.Amendments[published[i].Address] = *a
		}
	}
	manifest.Scanned[list.Name] = f.Now().Format(time.DateOnly)
	return nil
}

// mark writes warnings into outdated texts and archives amendments that all
// texts already contain.
func (f *Folder) mark(bodies map[string]string, manifest *Manifest, report *Report) error {
	warnings := map[string][]string{}
	for address, a := range manifest.Amendments {
		p := sources.Published{Date: a.Published, Number: a.Number}
		var left []string
		for _, target := range a.Targets {
			if _, ok := manifest.Acts[target]; ok && len(pending(p, []string{target}, bodies)) > 0 {
				left = append(left, target)
			}
		}
		if len(left) == 0 {
			if _, err := f.archive(Act{Path: a.Path, Date: a.Published, CheckedAt: a.Published}); err != nil && !errors.Is(err, fs.ErrNotExist) {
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
		if list.Applied {
			continue
		}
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
	words := stems(title)
	for address, a := range acts {
		name := stems(cmp.Or(a.Title, a.Topic))
		if len(name) > 1 && contains(words, name) {
			found = append(found, address)
		}
	}
	return found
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
