// Package reader answers rulaw commands from a finished knowledge base.
package reader

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/meoyawn/rulaw/internal/cite"
	"github.com/meoyawn/rulaw/internal/search"
	"github.com/meoyawn/rulaw/internal/store"
)

// Reader serves one open knowledge base.
type Reader struct {
	DB       *store.DB
	Embedder search.Embedder
	Today    string // YYYY-MM-DD
}

// Fragment is a found piece of an article.
type Fragment struct {
	Parts string `json:"parts,omitempty"` // "часть 2" or "пункт 1 - пункт 3"
	Text  string `json:"text"`
}

// Found is one article in search results.
type Found struct {
	Ref       string     `json:"ref"`
	Title     string     `json:"title"`
	Chapter   string     `json:"chapter,omitempty"`
	Fragments []Fragment `json:"fragments"`
	Notes     []string   `json:"notes,omitempty"`
}

// SearchReply is the outcome of a search.
type SearchReply struct {
	Results []Found `json:"results"`
	// WordsOnly is the reason why the search by meaning did not run.
	WordsOnly string   `json:"words_only,omitempty"`
	Outdated  []string `json:"outdated,omitempty"`
}

// Search finds articles for a question.
func (r *Reader) Search(ctx context.Context, request search.Request) (SearchReply, error) {
	documents, codes, err := r.documents(ctx)
	if err != nil {
		return SearchReply{}, err
	}
	var wanted []string
	for _, name := range request.Documents {
		resolved := cite.Documents(name, codes)
		if len(resolved) == 0 {
			return SearchReply{}, unknownAct(name, codes)
		}
		wanted = append(wanted, resolved...)
	}
	request.Documents = wanted
	result, err := search.Run(ctx, r.DB, r.Embedder, request)
	if err != nil {
		return SearchReply{}, err
	}
	reply := SearchReply{Results: []Found{}}
	if result.MeaningError != nil {
		reply.WordsOnly = result.MeaningError.Error()
	}
	var used []string
	for _, hit := range result.Hits {
		article, err := r.DB.ArticleByID(ctx, hit.Article)
		if err != nil {
			return SearchReply{}, err
		}
		found := Found{Ref: reference(article), Title: article.Title, Notes: article.Notes}
		if len(article.Path) > 0 {
			found.Chapter = article.Path[len(article.Path)-1]
		}
		for _, id := range hit.Chunks {
			chunk, err := r.DB.ChunkByID(ctx, id)
			if err != nil {
				return SearchReply{}, err
			}
			found.Fragments = append(found.Fragments, Fragment{span(chunk.From, chunk.To), chunk.Text})
		}
		reply.Results = append(reply.Results, found)
		used = append(used, article.Document)
	}
	reply.Outdated = r.outdated(documents, used)
	return reply, nil
}

// Full is a whole article.
type Full struct {
	Ref       string   `json:"ref"`
	Title     string   `json:"title,omitempty"`
	Redaction string   `json:"redaction"`
	URL       string   `json:"url"`
	Path      []string `json:"path,omitempty"`
	Repealed  bool     `json:"repealed,omitempty"`
	Text      string   `json:"text,omitempty"`
	Parts     []Size   `json:"parts,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

// Size describes a part without its text.
type Size struct {
	Part       string `json:"part"`
	Characters int    `json:"chars"`
	Begins     string `json:"begins"`
}

// GetReply holds the requested articles.
type GetReply struct {
	Articles []Full   `json:"articles"`
	Outdated []string `json:"outdated,omitempty"`
}

// Get returns articles by reference. Part narrows the text to one part, and
// outline replaces the text with a list of parts.
func (r *Reader) Get(ctx context.Context, references []string, part string, outline bool) (GetReply, error) {
	documents, codes, err := r.documents(ctx)
	if err != nil {
		return GetReply{}, err
	}
	reply := GetReply{}
	var used []string
	for _, text := range references {
		ref, err := cite.Parse(text, codes)
		if err != nil {
			return GetReply{}, err
		}
		before := len(reply.Articles)
		for _, code := range ref.Documents {
			articles, err := r.DB.Articles(ctx, code, ref.Number)
			if err != nil {
				return GetReply{}, err
			}
			document := documents[slices.IndexFunc(documents, func(d store.Document) bool { return d.Code == code })]
			for _, article := range articles {
				full, err := render(article, document, part, outline)
				if err != nil {
					return GetReply{}, err
				}
				reply.Articles = append(reply.Articles, full)
				used = append(used, code)
			}
		}
		if len(reply.Articles) == before {
			return GetReply{}, fmt.Errorf("no article %s in %s: see rulaw toc %s", ref.Number, strings.Join(ref.Documents, ", "), ref.Documents[0])
		}
	}
	reply.Outdated = r.outdated(documents, used)
	return reply, nil
}

func render(article store.Article, document store.Document, part string, outline bool) (Full, error) {
	full := Full{
		Ref: reference(article), Title: article.Title, Redaction: document.RedactionDate, URL: address(document),
		Path: article.Path, Repealed: article.Repealed, Notes: article.Notes,
	}
	switch {
	case outline:
		for _, p := range article.Parts {
			text := strings.Join(p.Paragraphs, "\n")
			full.Parts = append(full.Parts, Size{p.Label, len([]rune(text)), shorten(p.Paragraphs[0])})
		}
	case part == "":
		full.Text = article.Text()
	default:
		var labels []string
		for _, p := range article.Parts {
			if p.Label == strings.ToLower(part) || strings.HasSuffix(p.Label, " "+part) {
				full.Text = strings.Join(p.Paragraphs, "\n")
				full.Ref = p.Label + " " + full.Ref
				return full, nil
			}
			labels = append(labels, p.Label)
		}
		return Full{}, fmt.Errorf("%s has no part %q, its parts: %s", full.Ref, part, strings.Join(labels, ", "))
	}
	return full, nil
}

const previewLength = 100

func shorten(s string) string {
	runes := []rune(s)
	if len(runes) <= previewLength {
		return s
	}
	return strings.TrimSpace(string(runes[:previewLength])) + "…"
}

// Section is one heading of an act with the articles directly inside it.
type Section struct {
	Heading  string   `json:"heading"`
	Articles any      `json:"articles"` // "105 - 125" in the overview, or titles
	path     []string // from the root
}

// Contents lists an act's chapters. With a filter it lists the articles of
// chapters whose heading contains the filter.
func (r *Reader) Contents(ctx context.Context, name, filter string) ([]Section, error) {
	_, codes, err := r.documents(ctx)
	if err != nil {
		return nil, err
	}
	resolved := cite.Documents(name, codes)
	if len(resolved) == 0 {
		return nil, unknownAct(name, codes)
	}
	var sections []Section
	for _, code := range resolved {
		headings, err := r.DB.Headings(ctx, code)
		if err != nil {
			return nil, err
		}
		sections = append(sections, contents(headings, filter)...)
	}
	if len(sections) == 0 {
		return nil, fmt.Errorf("no chapter of %s contains %q", strings.Join(resolved, ", "), filter)
	}
	return sections, nil
}

func contents(headings []store.Heading, filter string) []Section {
	var sections []Section
	for start := 0; start < len(headings); {
		end := start + 1
		for end < len(headings) && slices.Equal(headings[end].Path, headings[start].Path) {
			end++
		}
		group := headings[start:end]
		start = end
		section := Section{Heading: strings.Join(group[0].Path, " / ")}
		if filter == "" {
			section.Articles = span(group[0].Number, group[len(group)-1].Number)
			sections = append(sections, section)
			continue
		}
		if !containsHeading(section.Heading, filter) {
			continue
		}
		titles := make([]string, len(group))
		for i, h := range group {
			titles[i] = h.Number + ". " + h.Title
			if h.Repealed {
				titles[i] = h.Number + " (утратила силу)"
			}
		}
		section.Articles = titles
		sections = append(sections, section)
	}
	return sections
}

// containsHeading matches whole numbers: "глава 1" is not "глава 12".
func containsHeading(heading, filter string) bool {
	pattern := regexp.QuoteMeta(strings.ToLower(strings.TrimSpace(filter)))
	return regexp.MustCompile(`(?:^|[^\pL\d])`+pattern+`(?:$|[^\d.]|\.(?:$|\D))`).MatchString(strings.ToLower(heading)) ||
		!regexp.MustCompile(`\d$`).MatchString(filter) && strings.Contains(strings.ToLower(heading), strings.ToLower(filter))
}

// Act is one loaded act.
type Act struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Redaction string `json:"redaction"`
	Next      string `json:"next,omitempty"`
	Checked   string `json:"checked"`
	Articles  int    `json:"articles"`
	Repealed  int    `json:"repealed,omitempty"`
	URL       string `json:"url"`
}

// StatusReply describes the knowledge base.
type StatusReply struct {
	Acts      []Act    `json:"acts"`
	Fragments int      `json:"fragments"`
	Pending   int      `json:"pending,omitempty"`
	Outdated  []string `json:"outdated,omitempty"`
}

// Status lists loaded acts with their redactions.
func (r *Reader) Status(ctx context.Context) (StatusReply, error) {
	documents, codes, err := r.documents(ctx)
	if err != nil {
		return StatusReply{}, err
	}
	reply := StatusReply{Outdated: r.outdated(documents, codes)}
	for _, d := range documents {
		checked, _, _ := strings.Cut(d.CheckedAt, "T")
		reply.Acts = append(reply.Acts, Act{d.Code, d.Name, d.RedactionDate, d.NextDate, checked, d.Articles, d.Repealed, address(d)})
	}
	reply.Fragments, reply.Pending, err = r.DB.Embeddings(ctx)
	return reply, err
}

// documents lists loaded acts; registered but never loaded ones have no text.
func (r *Reader) documents(ctx context.Context) (loaded []store.Document, codes []string, err error) {
	all, err := r.DB.Documents(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range all {
		if d.Articles > 0 {
			loaded = append(loaded, d)
			codes = append(codes, d.Code)
		}
	}
	return loaded, codes, nil
}

// outdated names acts among used whose next known redaction is already in
// force, though the knowledge base still holds the previous one.
func (r *Reader) outdated(documents []store.Document, used []string) []string {
	var codes []string
	for _, d := range documents {
		if d.NextDate != "" && d.NextDate <= r.Today && slices.Contains(used, d.Code) {
			codes = append(codes, d.Code)
		}
	}
	return codes
}

// Today formats a moment the way redaction dates are stored.
func Today(now time.Time) string { return now.Format(time.DateOnly) }

func reference(article store.Article) string {
	return "ст. " + article.Number + " " + article.Document
}

func address(d store.Document) string {
	return "http://actual.pravo.gov.ru/content/content.html#hash=" + d.Hash + "&ttl=1"
}

func span(from, to string) string {
	if from == to || from == "" || to == "" {
		return from + strings.TrimPrefix(to, from)
	}
	return from + " - " + to
}

func unknownAct(name string, codes []string) error {
	return fmt.Errorf("act %q is not in the knowledge base, want one of %s", name, strings.Join(codes, ", "))
}
