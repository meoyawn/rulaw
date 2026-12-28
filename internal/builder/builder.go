// Package builder makes the search base out of the folder with texts: the second
// step of the pipeline. It needs no network.
package builder

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/laws"
	"github.com/meoyawn/rulaw/internal/seed"
	"github.com/meoyawn/rulaw/internal/store"
)

// Model makes the vectors. Changing any field rebuilds all of them.
var Model = embed.Model{
	File:        "giga-embeddings-0826-3b-q8_0.gguf",
	QueryPrefix: "Instruct: Given a query, retrieve relevant passages\nQuery: ",
	Pooling:     "mean",
}

// Embedder turns fragments into normalized vectors.
type Embedder interface {
	Documents(ctx context.Context, texts []string) ([][]float32, error)
}

// Builder writes one knowledge base.
type Builder struct {
	Dir      string
	Laws     string // folder with texts
	Embedder Embedder
	Progress io.Writer // human-readable progress

	db *store.DB
}

const (
	minKept   = 0.9 // share of articles a new redaction must keep
	batchSize = 8   // fragments computed and saved at a time
	readAhead = 256 // fragments taken from the database at a time
)

// Open opens the search base and returns a function that closes it.
func (b *Builder) Open(ctx context.Context) (func() error, error) {
	db, err := store.Create(ctx, home.Database(b.Dir))
	if err != nil {
		return nil, err
	}
	b.db = db
	return db.Close, nil
}

// Update is the outcome of one act that changed.
type Update struct {
	Code     string        `json:"code"`
	From     string        `json:"from,omitempty"` // redaction dates
	To       string        `json:"to"`
	Articles int           `json:"articles"`
	Changes  store.Changes `json:"changes,omitzero"`
}

// Failure is an act that kept its previous redaction.
type Failure struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

// Report sums up a run.
type Report struct {
	Updated   []Update  `json:"updated,omitempty"`
	Unchanged int       `json:"unchanged"`
	Failed    []Failure `json:"failed,omitempty"`
	Embedded  int       `json:"embedded"`
	Fragments int       `json:"fragments"`
	Pending   int       `json:"pending"`
}

// Index loads changed texts of the registered acts and embeds what changed. An
// act that fails keeps its previous text and does not stop the others.
func (b *Builder) Index(ctx context.Context, force, skipVectors bool) (Report, error) {
	var report Report
	documents, err := b.documents(ctx)
	if err != nil {
		return report, err
	}
	manifest, err := laws.Load(b.Laws)
	if err != nil {
		return report, fmt.Errorf("no texts to index, run rulaw-build fetch first: %w", err)
	}
	for _, d := range documents {
		if err := b.indexAct(ctx, d, manifest, force, &report); err != nil {
			return report, err
		}
	}
	if !skipVectors {
		if report.Embedded, err = b.Embed(ctx); err != nil {
			return report, err
		}
	}
	report.Fragments, report.Pending, err = b.db.Embeddings(ctx)
	return report, err
}

func (b *Builder) indexAct(ctx context.Context, d store.Document, manifest laws.Manifest, force bool, report *Report) error {
	fail := func(err error) error {
		report.Failed = append(report.Failed, Failure{d.Code, err.Error()})
		return ctx.Err()
	}
	source, ok := find(manifest, d.Hash)
	if !ok {
		return fail(fmt.Errorf("%s has no text of this act, its address must be in SOURCES.md", b.Laws))
	}
	redaction, err := strconv.ParseInt(source.Key, 10, 64)
	if err != nil {
		return fail(fmt.Errorf("redaction %q of %s: %w", source.Key, source.Path, err))
	}
	if redaction == d.Redaction && d.Parser == act.Version {
		report.Unchanged++
		return b.db.Checked(ctx, d.Code, source.Next, source.CheckedAt)
	}
	text, err := laws.Read(b.Laws, source)
	if err != nil {
		return fail(err)
	}
	parsed, err := text.Act()
	if err != nil {
		return fail(fmt.Errorf("%s: %w", source.Path, err))
	}
	if !force {
		if err := plausible(d, parsed); err != nil {
			return fail(err)
		}
	}
	changes, err := b.db.Replace(ctx, d, store.Loaded{
		Redaction: redaction, RedactionDate: source.Date, NextDate: source.Next,
		CheckedAt: source.CheckedAt, Parser: act.Version,
	}, Model.File, parsed)
	if err != nil {
		return fmt.Errorf("save %s: %w", d.Code, err)
	}
	b.progress("%s: loaded the redaction of %s", d.Code, source.Date)
	report.Updated = append(report.Updated, Update{d.Code, d.RedactionDate, source.Date, len(parsed.Articles), changes})
	return nil
}

func find(manifest laws.Manifest, hash string) (laws.Act, bool) {
	for address, a := range manifest.Acts {
		if strings.Contains(address, "hash="+hash) {
			return a, true
		}
	}
	return laws.Act{}, false
}

// plausible refuses a redaction that lost many articles: most likely the
// portal's markup changed, and the old text is better than a broken new one.
func plausible(d store.Document, parsed act.Act) error {
	if kept := float64(len(parsed.Articles)); kept < minKept*float64(d.Articles) {
		return fmt.Errorf("the new redaction has %d articles instead of %d, keeping the old one; pass --force if this is right", len(parsed.Articles), d.Articles)
	}
	return nil
}

func (b *Builder) documents(ctx context.Context) ([]store.Document, error) {
	documents, err := b.db.Documents(ctx)
	if err != nil || len(documents) > 0 {
		return documents, err
	}
	for _, d := range seed.Documents {
		if err := b.db.AddDocument(ctx, d.Code, d.Name, d.Hash); err != nil {
			return nil, err
		}
	}
	return b.db.Documents(ctx)
}

// Embed computes missing vectors. Each finished batch is saved at once, so an
// interrupted run continues where it stopped.
func (b *Builder) Embed(ctx context.Context) (int, error) {
	if err := b.saveModel(ctx); err != nil {
		return 0, err
	}
	_, pending, err := b.db.Embeddings(ctx)
	if err != nil {
		return 0, err
	}
	done := 0
	started, reported := time.Now(), time.Now()
	for {
		inputs, err := b.db.PendingInputs(ctx, readAhead)
		if err != nil {
			return done, err
		}
		if len(inputs) == 0 {
			break
		}
		for batch := range slices.Chunk(inputs, batchSize) {
			texts := make([]string, len(batch))
			for i, p := range batch {
				texts[i] = p.Input
			}
			vectors, err := b.Embedder.Documents(ctx, texts)
			if err != nil {
				return done, err
			}
			if err := b.db.SaveVectors(ctx, batch, vectors); err != nil {
				return done, err
			}
			done += len(batch)
		}
		if time.Since(reported) > 15*time.Second && done < pending {
			left := time.Duration(float64(time.Since(started)) / float64(done) * float64(pending-done))
			b.progress("vectors: %d of %d, about %s left", done, pending, left.Round(time.Minute))
			reported = time.Now()
		}
	}
	if err := b.db.PruneVectors(ctx); err != nil {
		return done, err
	}
	return done, b.db.IndexVectors(ctx)
}

func (b *Builder) saveModel(ctx context.Context) error {
	return b.db.SetModel(ctx, Model)
}

// Add registers an act for search; the next run of Index loads it.
func (b *Builder) Add(ctx context.Context, code, name, hash string) error {
	if _, err := b.documents(ctx); err != nil {
		return err
	}
	manifest, err := laws.Load(b.Laws)
	if err != nil {
		return err
	}
	if _, ok := find(manifest, hash); !ok {
		return fmt.Errorf("%s has no text of %s: add the act to SOURCES.md and run rulaw-build fetch", b.Laws, hash)
	}
	return b.db.AddDocument(ctx, code, name, hash)
}

// Remove deletes an act and its text.
func (b *Builder) Remove(ctx context.Context, code string) error {
	return b.db.RemoveDocument(ctx, code)
}

func (b *Builder) progress(format string, args ...any) {
	_, _ = fmt.Fprintf(b.Progress, format+"\n", args...)
}
