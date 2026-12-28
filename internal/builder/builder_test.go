package builder_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/meoyawn/rulaw/internal/builder"
	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/laws"
	"github.com/meoyawn/rulaw/internal/pravo"
	"github.com/meoyawn/rulaw/internal/reader"
	"github.com/meoyawn/rulaw/internal/search"
	"github.com/meoyawn/rulaw/internal/seed"
	"github.com/meoyawn/rulaw/internal/sources"
	"github.com/meoyawn/rulaw/internal/store"
	"github.com/meoyawn/rulaw/internal/web"
)

// portal imitates actual.pravo.gov.ru for the seeded acts. Every act has the
// same articles; tests change КТМ, the last act, because the database reuses
// row numbers freed at the end of its tables.
type portal struct {
	*httptest.Server
	redaction int      // of КТМ
	next      string   // YYYYMMDD of its future redaction
	articles  []string // of КТМ: "number|title|text"
	failures  int      // requests to fail before serving again
	catalog   string
	texts     int // redaction texts served
	mu        sync.Mutex
}

var original = []string{
	"1|Залив|Вред имуществу соседа возмещает виновный.",
	"2|Кража|Тайное хищение наказывается штрафом.",
	"3|Отпуск|Ежегодный отпуск длится 28 дней.",
}

func newPortal(t *testing.T) *portal {
	p := &portal{redaction: 100, articles: original}
	for _, d := range seed.Documents {
		p.catalog += link(d.Hash, d.Name)
	}
	p.Server = httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.Close)
	return p
}

func link(hash, title string) string {
	return `<a href="http://actual.pravo.gov.ru/content/content.html#hash=` + hash + `&ttl=1" class="codex-item-text__link">` + title + `<br>`
}

func (p *portal) serve(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failures > 0 {
		p.failures--
		http.Error(w, "busy", http.StatusBadGateway)
		return
	}
	switch r.URL.Path {
	case "/codex/":
		_, _ = io.WriteString(w, p.catalog)
	case "/api/redactions/":
		var key struct{ Hash string }
		_ = json.Unmarshal([]byte(r.URL.Query().Get("t")), &key)
		type redaction struct {
			ID       int    `json:"redid"`
			Date     string `json:"reddate"`
			Status   string `json:"redstatus"`
			Complete bool   `json:"contentcomplete"`
		}
		var list []redaction
		for i, d := range seed.Documents {
			if d.Hash != key.Hash {
				continue
			}
			id := 200 + i
			if d.Code == "КТМ" {
				id = p.redaction
				if p.next != "" { // the portal lists future redactions first
					list = append(list, redaction{999, p.next, "не вступившая", true})
				}
			}
			list = append(list, redaction{id, fmt.Sprintf("2026%02d01", 1+id%12), "актуальная", true}, redaction{1, "19960101", "недействующая", true})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"redactions": list})
	case "/api/redtext", "/api/getcontent/":
		id := r.URL.Query().Get("t") + r.URL.Query().Get("rdk")
		articles := original
		if id == strconv.Itoa(p.redaction) {
			articles = p.articles
		}
		html, nodes := "", []map[string]any{}
		for i, a := range articles {
			f := strings.Split(a, "|")
			html += fmt.Sprintf(`<p id="p%d">Статья %s. %s</p><p id="q%d">%s</p>`, i, f[0], f[1], i, f[2])
			nodes = append(nodes, map[string]any{"id": "a" + f[0], "np": fmt.Sprintf("p%d", i), "npe": fmt.Sprintf("q%d", i), "unit": "статья"})
		}
		if strings.Contains(r.URL.Path, "redtext") {
			p.texts++
			_ = json.NewEncoder(w).Encode(map[string]string{"redtext": html})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": nodes})
	default:
		http.NotFound(w, r)
	}
}

// embedder gives texts about the same topic the same direction.
type embedder struct {
	embedded []string
	limit    int // texts before it breaks; 0 means it never does
	mu       sync.Mutex
}

var topics = []string{"залив", "краж", "отпуск"}

func vector(text string) []float32 {
	v := make([]float32, len(topics)+1)
	for i, topic := range topics {
		if strings.Contains(strings.ToLower(text), topic) {
			v[i] = 1
			return v
		}
	}
	v[len(topics)] = 1
	return v
}

func (e *embedder) Documents(_ context.Context, texts []string) ([][]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var vectors [][]float32
	for _, text := range texts {
		vectors = append(vectors, vector(text))
	}
	if e.limit > 0 && len(e.embedded)+len(texts) > e.limit {
		return nil, errors.New("power is out")
	}
	e.embedded = append(e.embedded, texts...)
	return vectors, nil
}

func (e *embedder) Question(_ context.Context, text string) ([]float32, error) {
	return vector(text), nil
}

// fixture runs both steps of the pipeline: portal to texts, texts to base.
type fixture struct {
	t        *testing.T
	portal   *portal
	texts    *laws.Folder
	embedder *embedder
	builder  *builder.Builder
}

func newFixture(t *testing.T) *fixture {
	p, e := newPortal(t), &embedder{}
	client := &web.Client{HTTP: p.Client()}
	texts := &laws.Folder{
		Dir: t.TempDir(), Progress: io.Discard,
		Now:    func() time.Time { return time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC) },
		Source: &sources.Client{Web: client, Portal: &pravo.Client{Web: client, BaseURL: p.URL + "/api/", CodesPage: p.URL + "/codex/"}},
	}
	return &fixture{t, p, texts, e, &builder.Builder{Dir: t.TempDir(), Laws: texts.Dir, Embedder: e, Progress: io.Discard}}
}

func (f *fixture) fetch(force bool) laws.Report {
	f.t.Helper()
	list := "## Россия\n\n### Кодексы\n\n"
	for _, d := range seed.Documents {
		list += "- **" + d.Name + ":** [открыть](http://actual.pravo.gov.ru/content/content.html#hash=" + d.Hash + "&ttl=1)\n"
	}
	entries, err := catalog.Parse(list)
	if err != nil {
		f.t.Fatal(err)
	}
	report, err := f.texts.Fetch(f.t.Context(), entries.Acts, force)
	if err != nil {
		f.t.Fatal(err)
	}
	return report
}

func (f *fixture) update(force bool) (builder.Report, error) {
	f.t.Helper()
	f.fetch(force)
	closeBase, err := f.builder.Open(f.t.Context())
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() {
		if err := closeBase(); err != nil {
			f.t.Error(err)
		}
	}()
	f.embedder.embedded = nil
	return f.builder.Index(f.t.Context(), force, false)
}

func (f *fixture) read(today string, use func(*reader.Reader)) {
	f.t.Helper()
	db, err := store.Open(f.t.Context(), home.Database(f.builder.Dir))
	if err != nil {
		f.t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	use(&reader.Reader{DB: db, Embedder: f.embedder, Today: today})
}

// find returns references found in КТМ.
func (f *fixture) find(question string, mode search.Mode) (refs []string) {
	f.t.Helper()
	f.read("2026-12-27", func(r *reader.Reader) {
		reply, err := r.Search(f.t.Context(), search.Request{Question: question, Documents: []string{"ктм"}, Mode: mode, Limit: 1})
		if err != nil {
			f.t.Fatal(err)
		}
		for _, found := range reply.Results {
			refs = append(refs, found.Ref)
		}
	})
	return refs
}

func TestUpdateReplacesOnlyChangedArticles(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.portal.failures = 1 // the portal is slow and sometimes fails
	report, err := f.update(false)
	if err != nil {
		t.Fatal(err)
	}
	acts := len(seed.Documents)
	if len(report.Updated) != acts || report.Pending != 0 || report.Fragments != acts*len(original) {
		t.Fatalf("first update: %+v", report)
	}

	if report, err = f.update(false); err != nil || report.Unchanged != acts || f.portal.texts != acts || len(f.embedder.embedded) != 0 {
		t.Errorf("update without news: %+v, %v; %d texts served, %d embedded", report, err, f.portal.texts, len(f.embedder.embedded))
	}

	f.portal.redaction, f.portal.next = 107, "20270301"
	f.portal.articles = []string{original[0], "2|Кража|Тайное хищение наказывается арестом.", original[2], "3.1|Премия|Премия выплачивается ежемесячно."}
	if report, err = f.update(false); err != nil {
		t.Fatal(err)
	}
	want := []builder.Update{{
		Code: "КТМ", From: "2026-05-01", To: "2026-12-01", Articles: 4,
		Changes: store.Changes{Added: []string{"3.1"}, Changed: []string{"2"}},
	}}
	if !reflect.DeepEqual(report.Updated, want) {
		t.Errorf("updated %+v, want %+v", report.Updated, want)
	}
	if embedded := strings.Join(f.embedder.embedded, "\n"); len(f.embedder.embedded) != 2 || !strings.Contains(embedded, "арестом") || !strings.Contains(embedded, "Премия") {
		t.Errorf("embedded %q, want only the changed and the added article", f.embedder.embedded)
	}
	if got := f.find("ежемесячная премия", search.Words()); !reflect.DeepEqual(got, []string{"ст. 3.1 КТМ"}) {
		t.Errorf("new article by words: %v", got)
	}
	if got := f.find("ежемесячная премия", search.Meaning()); !reflect.DeepEqual(got, []string{"ст. 3.1 КТМ"}) {
		t.Errorf("new article by meaning: %v", got)
	}
	if got := f.find("штраф", search.Words()); got != nil {
		t.Errorf("old wording is still found: %v", got)
	}
	for today, outdated := range map[string][]string{"2027-02-28": nil, "2027-03-01": {"КТМ"}} {
		f.read(today, func(r *reader.Reader) {
			status, err := r.Status(t.Context())
			if err != nil || !reflect.DeepEqual(status.Outdated, outdated) {
				t.Errorf("on %s outdated %v, %v; want %v", today, status.Outdated, err, outdated)
			}
		})
	}
}

func TestUpdateKeepsOldTextWhenNewOneLooksBroken(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, err := f.update(false); err != nil {
		t.Fatal(err)
	}
	// One article of three is gone, but the text is long enough to be fetched.
	f.portal.redaction, f.portal.articles = 107, []string{original[0], original[2] + strings.Repeat(" И ещё.", 20)}
	report, err := f.update(false)
	if err != nil || len(report.Failed) != 1 || report.Failed[0].Code != "КТМ" || report.Unchanged != len(seed.Documents)-1 {
		t.Fatalf("got %+v, %v; want КТМ to fail alone", report, err)
	}
	if got := f.find("хищение", search.Words()); !reflect.DeepEqual(got, []string{"ст. 2 КТМ"}) {
		t.Errorf("old text is lost: %v", got)
	}
	if report, err = f.update(true); err != nil || len(report.Updated) != 1 || report.Updated[0].Articles != 2 {
		t.Errorf("forced update: %+v, %v", report, err)
	}
}

func TestInterruptedVectorsContinue(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.embedder.limit = 20
	if _, err := f.update(false); err == nil {
		t.Fatal("want an error from the model")
	}
	done := len(f.embedder.embedded)
	f.embedder.limit = 0
	report, err := f.update(false)
	if err != nil || report.Pending != 0 || done == 0 || done+len(f.embedder.embedded) != report.Fragments {
		t.Errorf("after %d vectors the next run made %d of %d, %v", done, len(f.embedder.embedded), report.Fragments, err)
	}
}

func TestReaderSeesOneRedactionDuringUpdate(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, err := f.update(false); err != nil {
		t.Fatal(err)
	}
	f.read("2026-12-27", func(r *reader.Reader) {
		f.portal.redaction, f.portal.articles = 107, []string{original[0], "2|Кража|Наказывается арестом.", original[2]}
		if report, err := f.update(false); err != nil || len(report.Updated) != 1 {
			t.Fatalf("update beside a reader: %+v, %v", report, err)
		}
		reply, err := r.Get(t.Context(), []string{"КТМ 2"}, "", false)
		if err != nil || !strings.Contains(reply.Articles[0].Text, "штрафом") {
			t.Errorf("reader that started before the update got %+v, %v; want the old text", reply, err)
		}
	})
	if got := f.find("арест", search.Words()); !reflect.DeepEqual(got, []string{"ст. 2 КТМ"}) {
		t.Errorf("next reader does not find the new text: %v", got)
	}
}

func TestSearchCombinesMeaningAndWords(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if _, err := f.update(false); err != nil {
		t.Fatal(err)
	}
	// The vector knows nothing about "штраф", the words know nothing about "залив" here.
	if got := f.find("заливание", search.Meaning()); !reflect.DeepEqual(got, []string{"ст. 1 КТМ"}) {
		t.Errorf("by meaning: %v", got)
	}
	if got := f.find("ШТРАФЫ", search.Words()); !reflect.DeepEqual(got, []string{"ст. 2 КТМ"}) {
		t.Errorf("by another form of the word: %v", got)
	}
	f.read("2026-12-27", func(r *reader.Reader) {
		reply, err := r.Search(t.Context(), search.Request{Question: "отпуск", Keywords: "хищение", Documents: []string{"КТМ"}, Mode: search.Hybrid(), Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		var refs []string
		for _, found := range reply.Results {
			refs = append(refs, found.Ref)
		}
		if len(refs) != 2 || !strings.Contains(strings.Join(refs, " "), "ст. 2 ") || !strings.Contains(strings.Join(refs, " "), "ст. 3 ") {
			t.Errorf("hybrid with separate words: %v, want articles 2 and 3", refs)
		}
		r.Embedder = broken{}
		reply, err = r.Search(t.Context(), search.Request{Question: "хищение", Mode: search.Hybrid(), Limit: 1})
		if err != nil || len(reply.Results) != 1 || reply.WordsOnly == "" {
			t.Errorf("without the model: %+v, %v; want results by words and the reason", reply, err)
		}
	})
}

type broken struct{}

func (broken) Question(context.Context, string) ([]float32, error) {
	return nil, errors.New("no model")
}
