package laws_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/laws"
	"github.com/meoyawn/rulaw/internal/sources"
)

const (
	tax    = "https://bank/tax"
	noise  = "https://bank/noise"
	code   = "http://portal/#hash=ab"
	list   = "https://pravo/laws"
	change = "https://pravo/98.pdf"
)

var sourcesList = `## Россия

### Кодексы

- **Семейный кодекс:** [открыть](` + code + `)

## Татарстан

### Законы

- **Транспортный налог:** [№ 24-ЗРТ от 29.11.2002](` + tax + `) О транспортном налоге
- **Тишина ночью:** [№ 3-ЗРТ от 12.01.2010](` + noise + `) О соблюдении покоя граждан и тишины в ночное время
`

// site holds what official sites serve now.
type site struct {
	texts     map[string]sources.Text
	published []sources.Published
	codes     map[string]string
	loaded    int
}

func (s *site) Load(_ context.Context, address, have string) (*sources.Text, error) {
	text, ok := s.texts[address]
	if !ok {
		return nil, errors.New("HTTP 404")
	}
	if text.Key == have {
		return nil, nil
	}
	s.loaded++
	return &text, nil
}

func (s *site) Publication(ctx context.Context, p sources.Published, have string) (*sources.Text, error) {
	return s.Load(ctx, p.Address, have)
}

func (s *site) PublishedSince(_ context.Context, _, since, _ string) (found []sources.Published, _ error) {
	for _, p := range s.published {
		if p.Date >= since {
			found = append(found, p)
		}
	}
	return found, nil
}

func (s *site) Codes(context.Context) (map[string]string, error) {
	codes := map[string]string{}
	for hash, title := range s.codes {
		codes[hash] = title
	}
	return codes, nil
}

func text(key, date string, paragraphs ...string) sources.Text {
	var d act.Document
	for _, p := range paragraphs {
		d.Blocks = append(d.Blocks, act.Block{Text: p})
	}
	d.Blocks = append(d.Blocks, act.Block{Text: strings.Repeat("Прочие положения закона. ", 10)})
	return sources.Text{Key: key, Date: date, Document: d}
}

type fixture struct {
	t      *testing.T
	site   *site
	dir    string
	now    time.Time
	lists  []laws.List
	unread []string
}

func newFixture(t *testing.T) *fixture {
	return &fixture{t, &site{
		texts: map[string]sources.Text{
			code:  text("1", "2026-12-01", "Брак заключается в ЗАГСе."),
			tax:   text("1", "2025-11-25", "(В редакции Закона от 25.11.2025 г. № 70-ЗРТ)", "Ставка налога 10 рублей."),
			noise: text("1", "", "Шуметь ночью нельзя."),
		},
		codes: map[string]string{"ab": "Семейный кодекс"},
	}, t.TempDir(), time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC),
		[]laws.List{{Address: list, Level: catalog.Tatarstan, Name: "Закон Республики Татарстан", Read: true, ReportNew: true}}, nil}
}

func (f *fixture) fetch(markdown string) laws.Report {
	f.t.Helper()
	entries, err := catalog.Parse(markdown)
	if err != nil {
		f.t.Fatal(err)
	}
	return f.fetchActs(entries.Acts)
}

func (f *fixture) fetchActs(entries []catalog.Entry) laws.Report {
	f.t.Helper()
	folder := laws.Folder{
		Dir: f.dir, Source: f.site, Progress: io.Discard, Now: func() time.Time { return f.now },
		Lists: f.lists, Unread: f.unread,
	}
	report, err := folder.Fetch(f.t.Context(), entries, false)
	if err != nil {
		f.t.Fatal(err)
	}
	return report
}

func (f *fixture) file(path string) string {
	f.t.Helper()
	content, err := os.ReadFile(filepath.Join(f.dir, path))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(content)
}

func (f *fixture) holds(path string, parts ...string) {
	f.t.Helper()
	content := f.file(path)
	for _, part := range parts {
		if !strings.Contains(content, part) {
			f.t.Errorf("%s lacks %q:\n%s", path, part, content)
		}
	}
}

// holdsOnly checks that the folder has no other texts, old ones included.
func (f *fixture) holdsOnly(paths ...string) {
	f.t.Helper()
	var found []string
	if err := fs.WalkDir(os.DirFS(f.dir), ".", func(path string, _ fs.DirEntry, err error) error {
		if strings.Count(path, "/") > 1 { // lists of contents lie higher
			found = append(found, path)
		}
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	slices.Sort(paths)
	if !slices.Equal(found, paths) {
		f.t.Errorf("the folder holds %q, want only %q", found, paths)
	}
}

const (
	taxFile   = "Татарстан/Законы/2002-11-29 № 24-ЗРТ Транспортный налог.md"
	noiseFile = "Татарстан/Законы/2010-01-12 № 3-ЗРТ Тишина ночью.md"
	codeFile  = "Россия/Кодексы/Семейный кодекс.md"
)

func TestNewRedactionReplacesText(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if report := f.fetch(sourcesList); report.Added != 3 || len(report.Failed)+len(report.New) != 0 {
		t.Fatalf("first run: %+v", report)
	}
	f.holds(codeFile, "Брак заключается", "редакция: 2026-12-01", "источник: "+code)
	if report := f.fetch(sourcesList); report.Unchanged != 3 || f.site.loaded != 3 {
		t.Errorf("run without news: %+v, %d texts loaded", report, f.site.loaded)
	}

	f.now = f.now.AddDate(0, 3, 0)
	f.site.texts[code] = text("2", "2027-03-01", "Брак заключается онлайн.")
	report := f.fetch(sourcesList)
	if want := []laws.Update{{Path: codeFile, From: "2026-12-01", To: "2027-03-01"}}; !reflect.DeepEqual(report.Updated, want) {
		t.Errorf("updated %+v, want %+v", report.Updated, want)
	}
	f.holds(codeFile, "онлайн", "редакция: 2027-03-01")
	f.holdsOnly(codeFile, taxFile, noiseFile)
}

func TestFailuresKeepTheOldText(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.fetch(sourcesList)
	delete(f.site.texts, tax)
	f.site.texts[code] = sources.Text{Key: "2", Document: act.Document{Blocks: []act.Block{{Text: strings.Repeat("Технические работы. ", 7)}}}}
	report := f.fetch(sourcesList)
	if len(report.Failed) != 2 || !report.Failed[0].Kept || !report.Failed[1].Kept || report.Total != 3 {
		t.Errorf("got %+v, want the missing and the shrunken text to fail", report)
	}
	f.holds(taxFile, "Ставка налога 10 рублей.")
	f.holds(codeFile, "в ЗАГСе")
}

func TestRepealedActIsReportedAndMarked(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if report := f.fetch(sourcesList); len(report.Repealed) != 0 {
		t.Errorf("acts in force are reported as repealed: %q", report.Repealed)
	}
	repealed := text("2", "", "Шуметь ночью нельзя.")
	repealed.State = "Утратил силу - Закон от 26.12.2027 г. № 37-ЗРТ"
	f.site.texts[noise] = repealed
	// The second run finds nothing new, but the act is still not in force.
	for range 2 {
		if report := f.fetch(sourcesList); len(report.Repealed) != 1 {
			t.Fatalf("repealed %q, want one act", report.Repealed)
		} else {
			f.holds(report.Repealed[0], "внимание: источник отмечает, что акт больше не действует: "+repealed.State)
		}
	}
}

func TestRepealNoteAboveTheTitleMeansTheWholeAct(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		top  []act.Block
		want bool
	}{
		"whole act":           {[]act.Block{{Text: "Закон от 8 июля 1992 г."}, {Text: "Утратил силу - Закон от 26.12.2002 г. № 37-ЗРТ"}, {Text: "О штрафах"}}, true},
		"in brackets":         {[]act.Block{{Text: "(Утратил силу - Постановление от 23.09.1998 г. № 574)"}, {Text: "О пособиях"}}, true},
		"note of the portal":  {[]act.Block{{Text: "МОСКВА"}, {Notes: []string{"Утратило силу с 1 января 2017 г. - Постановление от 20.12.2016 № 689"}}, {Text: "О границах"}}, true},
		"ruling of the court": {[]act.Block{{Text: "Признано утратившим силу постановлением Пленума от 28.12.2006 г. № 64"}}, true},
		"broken sentence":     {[]act.Block{{Text: "Об аренде"}, {Text: "Постановлением от 6 июля 2004 г. N 320 настоящее постановление"}, {Text: "признано утратившим силу"}}, true},
		"one part":            {[]act.Block{{Text: "Утратило силу, за исключением пункта 2 - Постановление от 02.11.2022 № 1967"}, {Text: "О машинах"}}, false},
		"preamble":            {[]act.Block{{Text: "Принят 28 ноября 2002 года"}, {Text: "(Утратила силу - Закон от 14.10.2010 г. № 73-ЗРТ)"}, {Text: "Статья 1. Ставка"}}, false},
		"one article":         {[]act.Block{{Text: "О налоге"}, {Text: "Статья 1. Ставка"}, {Text: "(Утратила силу - Закон от 14.10.2010 г. № 73-ЗРТ)"}}, false},
	} {
		f := newFixture(t)
		repealed := f.site.texts[noise]
		repealed.Document.Blocks = append(test.top, repealed.Document.Blocks...)
		f.site.texts[noise] = repealed
		if report := f.fetch(sourcesList); (len(report.Repealed) == 1) != test.want {
			t.Errorf("%s: repealed %q, want %t", name, report.Repealed, test.want)
		}
	}
}

func TestRepealWaitsForItsDate(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.site.texts[noise] = text("1", "", "Утратил силу с 1 марта 2027 г. - Закон от 20.12.2026 № 90-ЗРТ", "О тишине")
	if report := f.fetch(sourcesList); len(report.Repealed) != 0 {
		t.Errorf("the act is in force until March, got %q", report.Repealed)
	}
	f.now = f.now.AddDate(0, 3, 0) // the source has nothing new
	if report := f.fetch(sourcesList); len(report.Repealed) != 1 || f.site.loaded != 3 {
		t.Errorf("repealed %q after %d downloads, want one act and no new download", report.Repealed, f.site.loaded)
	}
}

// Official lists keep naming repealed acts, only the text tells the truth.
func TestRepealedActOfAnOfficialListIsNotKept(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	entries, err := catalog.Parse(sourcesList)
	if err != nil {
		t.Fatal(err)
	}
	const order, stale = "https://bank/order", "https://bank/stale"
	f.site.texts[order] = text("1", "2025-01-10", "Порядок выдачи справок.")
	repealed := text("1", "2025-01-10", "Прежний порядок.")
	repealed.State = "Утратил силу - Постановление от 01.02.2026 г. № 5"
	f.site.texts[stale] = repealed
	own := entries.Acts
	if err := entries.Expand(catalog.Kind{Level: catalog.Tatarstan, Folder: "Постановления"}, []catalog.Listed{
		{Address: order, Number: "1", Signed: "2025-01-10", Title: "О справках"},
		{Address: stale, Number: "2", Signed: "2025-01-10", Title: "О прежнем порядке"},
	}); err != nil {
		t.Fatal(err)
	}
	const file = "Татарстан/Постановления/2025-01-10 № 1 О справках.md"
	if report := f.fetchActs(entries.Acts); report.Total != 4 || len(report.Failed) != 0 {
		t.Errorf("got %+v, want four acts without the repealed one", report)
	}
	f.holds(file, "Порядок выдачи справок.")

	f.unread = []string{"Татарстан/Постановления"} // the site with the list is down
	if report := f.fetchActs(own); len(report.Removed) != 0 || report.Total != 4 {
		t.Errorf("got %+v, want all acts kept while their list is not known", report)
	}
	f.unread = nil
	f.holds(file, "Порядок выдачи справок.")

	gone := text("2", "2026-02-01", "Порядок выдачи справок.")
	gone.State = repealed.State
	f.site.texts[order] = gone
	if report := f.fetchActs(entries.Acts); !reflect.DeepEqual(report.Removed, []string{file}) || report.Total != 3 {
		t.Errorf("got %+v, want %s removed", report, file)
	}
	f.holdsOnly(codeFile, taxFile, noiseFile)
}

func TestListedChangesMoveFiles(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.fetch(sourcesList)
	markdown := strings.Replace(sourcesList, "**Тишина ночью:**", "**Ночной шум:**", 1)
	markdown = strings.Replace(markdown, "- **Транспортный налог:**", "Удалено: ", 1)
	report := f.fetch(markdown)
	if !reflect.DeepEqual(report.Removed, []string{taxFile}) || report.Total != 2 {
		t.Errorf("got %+v, want %s removed", report, taxFile)
	}
	const renamed = "Татарстан/Законы/2010-01-12 № 3-ЗРТ Ночной шум.md"
	f.holds(renamed, "Шуметь ночью нельзя.", "о чём: Ночной шум")
	f.holdsOnly(codeFile, renamed)
}

func TestAmendmentsThatSourceHasNotApplied(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.site.published = []sources.Published{
		{Date: "2026-12-25", Number: "98-ЗРТ", Title: "О внесении изменений в отдельные законодательные акты Республики Татарстан", Address: change},
		{Date: "2026-12-20", Number: "90-ЗРТ", Title: "О семейных фермах", Address: "https://pravo/90.pdf"},
		{Date: "2026-12-19", Number: "89-ЗРТ", Title: "О переводе земельного участка в другую категорию", Address: "https://pravo/89.pdf"},
		{Date: "2025-11-26", Number: "70-ЗРТ", Title: "О внесении изменения в статью 5 Закона Республики Татарстан от 29 ноября 2002 года № 24-ЗРТ", Address: "https://pravo/70.pdf"},
	}
	f.site.texts[change] = text("x", "",
		"В соответствии с Законом Республики Татарстан от 12 января 2010 года № 3-ЗРТ решено:",
		"Внести в статью 5 Закона Республики Татарстан от 29 ноября 2002 года № 24-ЗРТ следующие изменения:")
	f.site.texts["https://pravo/70.pdf"] = text("y", "", "Внести в Закон Республики Татарстан от 29 ноября 2002 года № 24-ЗРТ изменение.")
	f.site.codes = map[string]string{"cd": "Цифровой кодекс"} // instead of the family one

	report := f.fetch(sourcesList)
	amendment := "Татарстан/Свежие поправки/2026-12-25 Закон Республики Татарстан № 98-ЗРТ.md"
	if !reflect.DeepEqual(report.Outdated, []string{taxFile}) {
		t.Errorf("outdated %v, want only %s", report.Outdated, taxFile)
	}
	if news := strings.Join(report.New, "\n"); len(report.New) != 2 || !strings.Contains(news, "О семейных фермах") || !strings.Contains(news, "Цифровой кодекс") {
		t.Errorf("new acts: %q", news)
	}
	if !reflect.DeepEqual(report.Unlisted, []string{"Россия/Кодексы/Семейный кодекс"}) {
		t.Errorf("unlisted codes: %v", report.Unlisted)
	}
	f.holds(taxFile, "внимание: есть более поздний акт, которого нет в этом тексте: "+amendment)
	f.holds(amendment, "меняет: "+taxFile, "следующие изменения")
	f.holds("СОДЕРЖАНИЕ.md", "Транспортный налог", "Внимание", amendment)

	f.site.texts[tax] = text("2", "2026-12-25", "(В редакции законов от 25.11.2025 г. № 70-ЗРТ; от 25.12.2026 г. № 98-ЗРТ)", "Ставка налога 12 рублей.")
	if report = f.fetch(sourcesList); len(report.Outdated) != 0 {
		t.Errorf("the text has the amendment, but is still outdated: %v", report.Outdated)
	}
	if content := f.file(taxFile); strings.Contains(content, "внимание:") {
		t.Errorf("the warning stays:\n%s", content)
	}
	if _, err := os.Stat(filepath.Join(f.dir, amendment)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the applied amendment stays: %v", err)
	}
}

// Two laws of 2004 and 2017 are both called "Об Общественной палате": only the
// number in the text of the amendment tells which one it changes.
func TestAmendmentNamesTheActByNumber(t *testing.T) {
	t.Parallel()
	const old, current = "https://bank/?nd=1", "https://bank/?nd=2"
	const list = `# Источники
## Татарстан

### Законы
- **Общественная палата, прежний закон:** [№ 103-ЗРТ от 14.10.2005](` + old + `) Об общественной палате Республики Татарстан
- **Общественная палата:** [№ 24-ЗРТ от 27.04.2017](` + current + `) Об Общественной палате Республики Татарстан
`
	for name, test := range map[string]struct {
		change  string
		scanned bool
		want    int
	}{
		"numbered text":  {change: "Внести в Закон Республики Татарстан от 27 апреля 2017 года № 24\u2011ЗРТ «Об Общественной палате» следующие изменения:", want: 1},
		"no number":      {change: "Внести в Закон Республики Татарстан «Об Общественной палате» следующие изменения:", want: 2},
		"misread number": {change: "Внести в Закон Республики Татарстан от 27 апреля 2017 года № 21-ЗРТ следующие изменения:", scanned: true, want: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			f.site.texts[old] = text("1", "", "Прежний закон.")
			f.site.texts[current] = text("2", "", "Действующий закон.")
			f.site.published = []sources.Published{{Date: "2025-12-26", Number: "49-ЗРТ", Title: "Закон Республики Татарстан «О внесении изменений в Закон Республики Татарстан «Об Общественной палате Республики Татарстан»", Address: change}}
			amendment := text("x", "", test.change)
			amendment.Scanned = test.scanned
			f.site.texts[change] = amendment
			report := f.fetch(list)
			if len(report.Outdated) != test.want || !strings.Contains(strings.Join(report.Outdated, "\n"), "№ 24-ЗРТ") {
				t.Errorf("outdated %q, want %d", report.Outdated, test.want)
			}
		})
	}
}

func TestCabinetCannotChangeALaw(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.lists = nil
	for _, l := range laws.Lists {
		if l.Name == "Кабинет Министров" {
			f.lists = append(f.lists, l)
		}
	}
	const rules = "https://bank/rules"
	f.site.texts[rules] = text("1", "", "Порядок для кафе.")
	f.site.published = []sources.Published{{Date: "2026-12-20", Number: "7", Address: change,
		Title: "О внесении изменений в постановление от 05.02.2011 № 81 «О порядке работы кафе» и о мерах по Закону от 12.01.2010 № 3-ЗРТ «О соблюдении покоя граждан и тишины в ночное время»"}}
	f.site.texts[change] = text("x", "", "Внести в постановление от 05.02.2011 № 81 изменения: по Закону от 12.01.2010 № 3-ЗРТ шуметь нельзя.")
	report := f.fetch(sourcesList + "\n### Постановления и указы\n\n- **Кафе ночью:** [Кабмин РТ № 81 от 05.02.2011](" + rules + ") О порядке работы кафе\n")
	if len(report.Outdated) != 1 || !strings.Contains(report.Outdated[0], "№ 81 Кафе ночью") {
		t.Errorf("outdated %q, want only the resolution", report.Outdated)
	}
}

// The federal portal adds a redaction weeks after the Government has published
// an amendment, for example the traffic rules that apply from the next spring.
func TestGovernmentAmendmentBeforeThePortalAppliesIt(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.lists = nil
	for _, l := range laws.Lists {
		if l.Name == "Правительство РФ" {
			f.lists = append(f.lists, l)
		}
	}
	const traffic = "http://portal/#hash=cd"
	f.site.texts[traffic] = text("1", "2026-07-07", "(В редакции постановления от 07.07.2026 № 900)", "Пешеходы идут по тротуару.")
	f.site.published = []sources.Published{
		{Date: "2026-11-30", Number: "1622", Title: "О внесении изменений в постановление Совета Министров - Правительства Российской Федерации от 23 октября 1993 г. № 1090", Address: change},
		{Date: "2026-07-08", Number: "900", Title: "О внесении изменений в постановление Совета Министров - Правительства Российской Федерации от 23 октября 1993 г. № 1090", Address: "https://pravo/900.pdf"},
	}
	f.site.texts[change] = text("x", "", "Пункт 1 изложить в новой редакции.")
	report := f.fetch(sourcesList + `
## Россия

### Постановления Правительства

- **Правила дорожного движения:** [Постановление Правительства № 1090 от 23.10.1993](` + traffic + `) О Правилах дорожного движения
`)
	if len(report.Outdated) != 1 || !strings.Contains(report.Outdated[0], "№ 1090 Правила дорожного движения") {
		t.Fatalf("outdated %q, want only the traffic rules", report.Outdated)
	}
	f.holds(report.Outdated[0], "2026-11-30 Правительство РФ № 1622")
}

// The bank puts federal laws into the texts days after the official portal has
// published their scans.
func TestFederalLawsBeforeTheBankAppliesThem(t *testing.T) {
	t.Parallel()
	const (
		first, second, land = "http://portal/#hash=n1", "http://portal/#hash=n2", "http://portal/#hash=zk"
		intro, tourism      = "http://portal/#hash=137", "http://portal/#hash=132"
		folder              = "Россия/Свежие поправки/2026-12-28 Федеральный закон № "
		gazette             = " (Собрание законодательства Российской Федерации, 2001, № 44, ст. 4148) дополнить словами «Федеральным законом от 24 ноября 1996 года № 132-ФЗ»:"
	)
	const list = `## Россия
### Кодексы
- **Налоговый кодекс, часть первая:** [открыть](` + first + `)
- **Налоговый кодекс, часть вторая:** [открыть](` + second + `)
- **Земельный кодекс:** [открыть](` + land + `)
### Федеральные законы
- **Ввод Земельного кодекса:** [№ 137-ФЗ от 25.10.2001](` + intro + `) О введении в действие Земельного кодекса Российской Федерации
- **Туризм:** [№ 132-ФЗ от 24.11.1996](` + tourism + `) Об основах туристской деятельности в Российской Федерации
`
	f := newFixture(t)
	f.lists = nil
	for _, l := range laws.Lists {
		if l.Name == "Федеральный закон" {
			f.lists = append(f.lists, l)
		}
	}
	f.now = time.Date(2026, 12, 28, 21, 0, 0, 0, time.UTC)
	for _, address := range []string{first, second, land, intro} {
		f.site.texts[address] = text("1", "2026-12-01", "Текст в силе.")
	}
	f.site.texts[tourism] = text("1", "2026-12-16", "(Дополнение с 01.09.2027 - Федеральный закон от 16.12.2026 № 410-ФЗ)") // others only mention it
	publish := func(date, number, title string, scanned bool, paragraphs ...string) {
		address := "https://pravo/" + number
		f.site.published = append(f.site.published, sources.Published{Date: date, Number: number, Title: title, Address: address, Hash: number})
		if paragraphs != nil {
			published := text(number, "", paragraphs...)
			published.Scanned = scanned
			f.site.texts[address] = published
		}
	}
	const several = "О внесении изменений в отдельные законодательные акты Российской Федерации"
	changesThree := []string{
		"Внести в Федеральный закон от 25 октября 2001 года № 137-ФЗ «О введении в действие Земельного", "2 100088 71090 2", // a page break
		"кодекса Российской Федерации»" + gazette,
		"Внести в части первую и вторую Налогового кодекса Российской Федерации (Собрание", "законодательства Российской Федерации, 2000, № 32, ст. 3340):",
	}
	publish("2026-12-28", "421-ФЗ", "О внесении изменений в часть вторую Налогового кодекса Российской Федерации", true,
		"Внести в часть вторую Налогового кодекса Российской Федерации"+gazette, "Доходы от цифровой валюты облагаются по статье 5 Земельного кодекса.")
	publish("2026-12-28", "413-ФЗ", several, true, changesThree...)
	publish("2026-12-28", "415-ФЗ", "О внесении изменения в статью 18 Федерального закона «О внесении изменений в Земельный кодекс Российской Федерации»", true,
		"Внести в статью 18 Федерального закона от 8 августа 2024 года № 232-ФЗ «О внесении изменений в Земельный кодекс Российской Федерации»"+gazette)
	publish("2026-12-16", "410-ФЗ", several, false, "Внести в Федеральный закон от 24 ноября 1996 года № 132-ФЗ «Об основах туристской деятельности»"+gazette)
	publish("2026-12-16", "402-ФЗ", "О ратификации Протокола о внесении изменений в Договор о дружбе", true) // no need to read it
	publish("2026-12-28", "440-ФЗ", "О внесении изменений в Земельный кодекс Российской Федерации", true)    // the site has lost its scan

	report := f.fetch(list)
	const firstFile, secondFile, introFile = "Россия/Кодексы/Налоговый кодекс, часть первая.md", "Россия/Кодексы/Налоговый кодекс, часть вторая.md", "Россия/Федеральные законы/2001-10-25 № 137-ФЗ Ввод Земельного кодекса.md"
	if want := []string{secondFile, firstFile, introFile}; len(report.Failed) != 1 || !strings.Contains(report.Failed[0].Error, "440-ФЗ") || !reflect.DeepEqual(report.Outdated, want) {
		t.Fatalf("failed %+v, outdated %q, want %q", report.Failed, report.Outdated, want)
	}
	f.holds(secondFile, folder+"413-ФЗ.md", folder+"421-ФЗ.md")
	f.holds(folder+"421-ФЗ.md", "меняет: "+secondFile+"\n", "Доходы от цифровой валюты", "распознан со скана")
	f.holds(folder+"415-ФЗ.md", "меняет: в папке таких актов не нашлось")

	loaded := f.site.loaded
	report = f.fetch(list)
	if again := f.site.loaded - loaded; again != 1 || len(report.Outdated) != 3 {
		t.Errorf("read %d texts, want only № 410-ФЗ and no scans; outdated %q", again, report.Outdated)
	}
	f.site.published = f.site.published[:len(f.site.published)-1]

	// The bank has typed № 413-ФЗ, but put it only into two of the three acts.
	f.now = f.now.AddDate(0, 0, 14)
	f.site.texts[first] = text("2", "2027-01-01", "(В редакции федерального закона от 28.12.2026 № 413-ФЗ)")
	f.site.texts[second] = text("2", "2027-01-01", "(В редакции федеральных законов от 28.12.2026 № 421-ФЗ, от 28.12.2026 № 413-ФЗ)")
	f.site.texts["https://pravo/413-ФЗ"] = text("typed", "", changesThree...)
	if report = f.fetch(list); !reflect.DeepEqual(report.Outdated, []string{introFile}) {
		t.Errorf("outdated %q, want only the act that the bank has missed", report.Outdated)
	}
	f.holds(folder+"413-ФЗ.md", "меняет: "+introFile+"\n")
	if strings.Contains(f.file(folder+"413-ФЗ.md"), "со скана") {
		t.Error("the text of the bank must take the place of the scan")
	}
	f.now = f.now.AddDate(0, 1, 0)
	f.fetch(list)
	left, err := os.ReadDir(filepath.Join(f.dir, "Россия/Свежие поправки"))
	if err != nil || len(left) != 1 || !strings.Contains(left[0].Name(), "413-ФЗ") {
		t.Errorf("amendments left: %v, %v; want only № 413-ФЗ, others are applied or change nothing here", left, err)
	}
}

func TestRedactionDateFromTheText(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		source     string
		paragraphs []string
		want       string
	}{
		"dates in the next paragraph": {paragraphs: []string{"С изменениями и дополнениями от:", "22 марта, 22 ноября 2007 г., 17 декабря 2025 г.", "Правила от 1 июля 2026 года"}, want: "редакция: 2025-12-17"},
		"rules of the future":         {paragraphs: []string{"(в редакции закона от 25.11.2025, пункт 3 действует с 01.01.2028)"}, want: "редакция: 2025-11-25"},
		"unknown date of the source":  {source: "3000-01-01", paragraphs: []string{"(в редакции закона от 25.11.2025)"}, want: "редакция: 2025-11-25"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			f.site.texts[tax] = text("9", test.source, append(test.paragraphs, "Ставка налога 10 рублей.")...)
			f.fetch(sourcesList)
			f.holds(taxFile, test.want+"\n")
		})
	}
}

func TestAmendmentsPublishedSeparatelyFollowTheText(t *testing.T) {
	t.Parallel()
	const rules, applied, second, third = "https://kzn/rules.rtf", "https://kzn/1.pdf", "https://kzn/2.pdf", "https://kzn/3.pdf"
	const file = "Казань/Городская Дума/2006-10-18 № 4-12 Благоустройство.md"
	entry := func(changes string) string {
		return "## Казань\n### Городская Дума\n- **Благоустройство:** [Дума № 4-12 от 18.10.2006](" + rules + ") Правила\n  - Правки: [№ 1-1 от 01.03.2024](" + applied + ")" + changes
	}
	list := entry(", [№ 3-3 от 03.03.2026](" + third + "), [№ 2-2 от 02.02.2025](" + second + ")")
	f := newFixture(t)
	f.site.texts[rules] = text("r", "", "(в редакции решения от 01.03.2024 № 1-1)", "1. Заборы запрещены.")
	scan := text("2", "", "Пункт 1 дополнить словами «кроме детских площадок».")
	scan.Scanned = true
	f.site.texts[second] = scan

	report := f.fetch(list)
	if len(report.Failed) != 1 || !report.Failed[0].Kept || report.Total != 1 {
		t.Fatalf("one amendment cannot be read: %+v", report)
	}
	f.holds(file, "Заборы запрещены", "## Правка от 02.02.2025 № 2-2", "кроме детских", "по порядку: № 2-2 от 02.02.2025 (распознана со скана)\n", "ещё не внёс в текст правки: № 3-3 от 03.03.2026")
	change := text("3", "", "Пункт 1 исключить. С изменениями и дополнениями от: 1 ноября 2026 г.")
	change.Tables = true
	f.site.texts[third] = change
	if report = f.fetch(list); len(report.Failed) != 0 {
		t.Errorf("the next run must try again: %+v", report)
	}
	content := f.file(file)
	f.holds(file, "редакция: 2024-03-01\n", "таблицы восстановлены из PDF")
	if a, b := strings.Index(content, "№ 2-2\n"), strings.Index(content, "№ 3-3\n"); a < 0 || b < a || strings.Contains(content, "## Правка от 01.03.2024") {
		t.Errorf("want the two missing amendments in order:\n%s", content)
	}
	loaded := f.site.loaded
	if report = f.fetch(list); report.Unchanged != 1 || f.site.loaded != loaded {
		t.Errorf("run without news: %+v, %d texts loaded", report, f.site.loaded-loaded)
	}
	f.fetch(strings.Replace(list, ") Правила", ") Правила, текст с правками от 02.02.2025", 1))
	f.holds(file, "редакция: 2025-02-02\n", "## Правка от 03.03.2026 № 3-3")
	if strings.Contains(f.file(file), "## Правка от 02.02.2025") {
		t.Errorf("the list says that the text has this amendment:\n%s", f.file(file))
	}
	if f.fetch(entry("")); strings.Contains(f.file(file), "№ 2-2") {
		t.Errorf("an amendment that left the list stays:\n%s", f.file(file))
	}
}
