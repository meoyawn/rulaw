package sources_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/meoyawn/rulaw/internal/pravo"
	"github.com/meoyawn/rulaw/internal/sources"
	"github.com/meoyawn/rulaw/internal/web"
)

// redirect sends requests for official sites to the test server.
type redirect struct{ host string }

func (r redirect) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.URL.Path = "/" + request.URL.Hostname() + request.URL.Path
	request.URL.Scheme, request.URL.Host = "http", r.host
	return http.DefaultTransport.RoundTrip(request)
}

func client(t *testing.T, pages map[string]string) *sources.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		address := r.URL.Path
		if r.URL.RawQuery != "" {
			address += "?" + r.URL.RawQuery
		}
		best := ""
		for part := range pages {
			if strings.Contains(address, part) && len(part) > len(best) {
				best = part
			}
		}
		if best == "" {
			http.NotFound(w, r)
			return
		}
		if pages[best] == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.WriteString(w, pages[best])
	}))
	t.Cleanup(server.Close)
	c := &web.Client{HTTP: &http.Client{Transport: redirect{strings.TrimPrefix(server.URL, "http://")}}}
	today := func() time.Time { return time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC) }
	return &sources.Client{Web: c, Portal: &pravo.Client{Web: c, BaseURL: pravo.DefaultBaseURL}, Now: today}
}

func windows1251(t *testing.T, page string) string {
	t.Helper()
	encoded, err := charmap.Windows1251.NewEncoder().String(page)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func TestBankTellsWhichAmendmentsAreNotInTheText(t *testing.T) {
	t.Parallel()
	address := "http://pravo.gov.ru/proxy/ips/?docbody=&nd=102915462"
	c := client(t, map[string]string{
		"docbody": windows1251(t, `<select name="doc_editions"><option value='0'>Исходная редакция</option>
<option value='1' selected>1 - от 05.03.2021 № П/0100 (изм.)</option><option value='n' class='blue'>2 - от 29.10.2021 № П/0492 (изм.)(не готова)</option></select>
<iframe src="?doc_itself=&nd=102915462&page=1&rdk=1"></iframe>`),
		"page=all": windows1251(t, `<script>getElementById("text_content")</script><div id="text_content"><p class="C">Глава 1. Участки</p><p>1. Виды участков.</p></div>`),
	})
	got, err := c.Load(t.Context(), address, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Date != "2021-03-05" || !reflect.DeepEqual(got.Missing, []string{"от 29.10.2021 № П/0492"}) {
		t.Errorf("date %q, missing %q", got.Date, got.Missing)
	}
	if text := got.Document.Markdown(); text != "#### Глава 1. Участки\n\n1. Виды участков.\n" {
		t.Errorf("text %q", text)
	}
	if again, err := c.Load(t.Context(), address, got.Key); again != nil || err != nil {
		t.Errorf("unchanged act: %+v, %v", again, err)
	}
}

func TestPortalTextWithoutContents(t *testing.T) {
	t.Parallel()
	c := client(t, map[string]string{
		"/redactions/": `{"redactions":[{"redid":7,"reddate":"20261201","actual":false,"redstatus":"актуальная","statename":"Утратил силу","contentcomplete":false},{"redid":8,"reddate":"20270101","actual":false,"redstatus":"не вступившая","statename":"Действует"}]}`,
		"/redtext":     `{"redtext":"<p>Статья 1. Процедура</p><p>Споры решает посредник.</p>"}`,
	})
	got, err := c.Load(t.Context(), "http://actual.pravo.gov.ru/content/content.html#hash="+strings.Repeat("a", 64)+"&ttl=1", "")
	if err != nil {
		t.Fatal(err)
	}
	if text := got.Document.Markdown(); got.Key != "7" || got.Date != "2026-12-01" || got.State != "Утратил силу" || text != "###### Статья 1. Процедура\n\nСпоры решает посредник.\n" {
		t.Errorf("key %s, date %s, text %q", got.Key, got.Date, text)
	}
}

func TestActWhoseTextThePortalHasNotTyped(t *testing.T) {
	t.Parallel()
	const (
		address = "http://actual.pravo.gov.ru/content/content.html#hash=ab&ttl=1"
		file    = "http://publication.pravo.gov.ru/file/pdf?eoNumber=0001202612280020"
	)
	site := func(status, caption, text string) *sources.Client {
		return client(t, map[string]string{
			"/redactions/":              `{"redactions":[{"redid":9,"reddate":"20261228","redstatus":"` + status + `","statename":"Действует без изменений","redinitial":` + strconv.FormatBool(strings.Contains(caption, "исходная")) + `,"redcaption":"` + caption + `"}]}`,
			"/card/":                    `{"docimagepath":"http://publication.pravo.gov.ru/Document/View/0001202612280020"}`,
			"eoNumber=0001202612280020": `<p>Статья 1. Арктика</p>`,
			"/redtext":                  `{"redtext":"<p>` + text + `</p>"}`,
		})
	}
	waiting := site("актуальная", " исходная, актуальная (текст  не готов)", "Подготовка текста редакции")
	typed := site("актуальная", " исходная, актуальная", "Статья 1. Арктическая зона")
	mislabeled := site("актуальная", " исходная, актуальная (текст  не готов)", "Статья 1. Арктическая зона") // so are hundreds of old acts
	future := site("не вступившая", " исходная, вступает в силу 01.09.2027", "Статья 1. Арктическая зона")
	listed := func(c *sources.Client, have string) (*sources.Text, error) { return c.Load(t.Context(), address, have) }
	published := func(c *sources.Client, have string) (*sources.Text, error) {
		return c.Publication(t.Context(), sources.Published{Address: file, Hash: "ab"}, have)
	}
	for name, test := range map[string]struct {
		load  func(*sources.Client, string) (*sources.Text, error)
		ready *sources.Client
	}{
		"act of a list":            {listed, typed},
		"mislabeled act":           {listed, mislabeled},
		"publication":              {published, typed},
		"mislabeled publication":   {published, mislabeled},
		"publication not in force": {published, future},
	} {
		scan, err := test.load(waiting, "")
		if err != nil || scan.Document.Markdown() != "###### Статья 1. Арктика\n" {
			t.Errorf("%s: %+v, %v, want the official file", name, scan, err)
			continue
		}
		if again, err := test.load(waiting, scan.Key); again != nil || err != nil {
			t.Errorf("%s: the file is read again: %+v, %v", name, again, err)
		}
		if text, err := test.load(test.ready, scan.Key); err != nil || text == nil || text.Document.Markdown() != "###### Статья 1. Арктическая зона\n" {
			t.Errorf("%s: %+v, %v, want the text of the portal instead of the file", name, text, err)
		}
	}
	amended := site("актуальная", " с 29.12.2026, актуальная (текст  не готов)", "Подготовка текста редакции")
	if text, err := listed(amended, "old text"); err == nil {
		t.Errorf("the original file replaces the text of an amended act: %+v", text)
	}
	if text, err := listed(future, ""); err == nil {
		t.Errorf("an act that is not in force is taken for a current one: %+v", text)
	}
}

func TestOfficeFilesAndCourtPages(t *testing.T) {
	t.Parallel()
	c := client(t, map[string]string{
		"rules.rtf":          `{\rtf1\ansi\ansicpg1251\pard\qc \'c3\'eb\'e0\'e2\'e0 1\par\pard\ql 155.5. HYPERLINK "http://x.ru/?id=1" \\l "sub_1"\'c7\'e0\'e1\'ee\'f0\par}`,
		"documents/all/7769": `<p>Меню</p><div class="text-text-primary x">1. Разбой опасен.<br><br>2. Суды учитывают это.</div><footer>Контакты</footer>`,
		"o-kazani/ustav":     `<div class="content-left"><p>История Казани</p></div><div class="content-gray"><html><head><title>Complex</title></head><p>Статья 1. Казань</p></div><footer>Контакты</footer><noscript><img></noscript>`,
	})
	for address, want := range map[string]string{
		"https://kzn.ru/files/rules.rtf":         "#### Глава 1\n\n155.5. Забор\n",
		"https://kzn.ru/o-kazani/ustav":          "###### Статья 1. Казань\n",
		"https://www.vsrf.ru/documents/all/7769": "1. Разбой опасен.\n\n2. Суды учитывают это.\n",
	} {
		got, err := c.Load(t.Context(), address, "")
		if err != nil {
			t.Errorf("%s: %v", address, err)
			continue
		}
		if text := got.Document.Markdown(); text != want {
			t.Errorf("%s: %q, want %q", address, text, want)
		}
	}
}

func TestPublicationLists(t *testing.T) {
	t.Parallel()
	item := func(date, number, title, file string) string {
		return `<div class='n-docs-item'><div class='n-docs-num n-docs-date n-docs-highlight'> ` + date + ` </div><a href='/x' class='n-docs-title-link'> <b>` + number + `</b> | ` + title + ` </a><a href="/file/npa/` + file + `.pdf">PDF</a></div>`
	}
	c := client(t, map[string]string{
		"page=1&limit":         item("25.12.2026", "98-ЗРТ", "Закон &quot;О фермах&quot;", "98") + item("24.12.2026", "92-ЗРТ", "Закон о налоге", "92"),
		"&limit":               `<p>Пусто</p>`,
		"page=2&limit":         item("17.12.2014", "120-ЗРТ", "Старый закон", "120"),
		"month=2026-12&page=1": `<div class="documents-page-item"><p class="law-name"> 98-ЗРТ от 25.12.2026 </p><p>О &laquo;фермах&raquo;</p><a href="/file/gossov/docs/law_1.pdf"></a><a href="/file/gossov/docs/law_2.docx"></a></div>`,
		"month=2026":           `<p>Ничего не найдено</p>`,
		"Index=1":              `{"pagesTotalCount":2,"items":[{"eoNumber":"0001","publishDateShort":"2026-12-16T00:00:00","number":"410-ФЗ","name":"\"О туризме\""},{"eoNumber":"0002","publishDateShort":"2026-01-01T00:00:00","number":"1-ФЗ","name":"О старом"}]}`,
		"attrsearch":           `{"docscount":1,"docs":[{"dochash":"ab","docstate":"Не вступил в силу","docpass0date":"20261216","docimagepath":"http://publication.pravo.gov.ru/Document/View/0001"}]}`,
	})
	regional, err := c.PublishedSince(t.Context(), "https://pravo.tatarstan.ru/kazan/duma", "2026-12-01", "2026-12-27")
	if want := []sources.Published{
		{Date: "2026-12-25", Number: "98-ЗРТ", Title: `Закон "О фермах"`, Address: "https://pravo.tatarstan.ru/file/npa/98.pdf"},
		{Date: "2026-12-24", Number: "92-ЗРТ", Title: "Закон о налоге", Address: "https://pravo.tatarstan.ru/file/npa/92.pdf"},
	}; err != nil || !reflect.DeepEqual(regional, want) {
		t.Errorf("regional %+v, %v", regional, err)
	}
	council, err := c.PublishedSince(t.Context(), sources.Council, "2026-11-20", "2026-12-27")
	if want := []sources.Published{{Date: "2026-12-25", Number: "98-ЗРТ", Title: "О «фермах»", Address: "https://gossov.tatarstan.ru/file/gossov/docs/law_2.docx"}}; err != nil || !reflect.DeepEqual(council, want) {
		t.Errorf("council %+v, %v", council, err)
	}
	federal, err := c.PublishedSince(t.Context(), sources.FederalLaws, "2026-12-01", "2026-12-27")
	if want := []sources.Published{{Date: "2026-12-16", Number: "410-ФЗ", Title: "О туризме", Address: "http://publication.pravo.gov.ru/file/pdf?eoNumber=0001", Hash: "ab"}}; err != nil || !reflect.DeepEqual(federal, want) {
		t.Errorf("federal %+v, %v", federal, err)
	}
}

// The list of the Cabinet repeats its seventh page for ever, older acts are
// only in the calendar.
func TestPublicationListThatStopsEarly(t *testing.T) {
	t.Parallel()
	item := func(date, number string) string {
		return `<div class='n-docs-item'><div class='n-docs-num n-docs-date n-docs-highlight'> ` + date + ` </div><a href='/x' class='n-docs-title-link'> <b>` + number + `</b> | Постановление </a><a href="/file/npa/` + number + `.pdf">PDF</a></div>`
	}
	c := client(t, map[string]string{
		"page=1&limit":    item("25.12.2026", "3"),
		"&limit":          item("24.12.2026", "2"),
		"date=":           `<p>Пусто</p>`,
		"date=2026-12-24": item("24.12.2026", "2"),
		"date=2026-12-20": item("20.12.2026", "1"),
	})
	found, err := c.PublishedSince(t.Context(), "https://pravo.tatarstan.ru/npa_kabmin/post", "2026-12-19", "2026-12-27")
	if err != nil {
		t.Fatal(err)
	}
	var numbers []string
	for _, p := range found {
		numbers = append(numbers, p.Number)
	}
	if want := []string{"3", "2", "1"}; !reflect.DeepEqual(numbers, want) {
		t.Errorf("numbers %v, want %v", numbers, want)
	}
}
