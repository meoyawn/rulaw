// Package builder creates and updates the knowledge base.
package builder

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/corpus"
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/pravo"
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
	Portal   *pravo.Client
	Embedder Embedder
	Progress io.Writer // human-readable progress
	Now      func() time.Time

	db *store.DB
}

const (
	portalRequests = 3   // at once; the state portal is slow
	minKept        = 0.9 // share of articles a new redaction must keep
	batchSize      = 8   // fragments computed and saved at a time
	readAhead      = 256 // fragments taken from the database at a time
)

// Open locks the data directory and opens the knowledge base in it.
func (b *Builder) Open(ctx context.Context) (func() error, error) {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(b.Dir, "build.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		return nil, fmt.Errorf("another rulaw-build is working in %s", b.Dir)
	}
	b.db, err = store.Create(ctx, home.Database(b.Dir))
	if err != nil {
		_ = lock.Close()
		return nil, err
	}
	return func() error { return errors.Join(b.db.Close(), lock.Close()) }, nil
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

// Report sums up an update.
type Report struct {
	Updated   []Update          `json:"updated,omitempty"`
	Unchanged int               `json:"unchanged"`
	Failed    []Failure         `json:"failed,omitempty"`
	Unlisted  []string          `json:"unlisted,omitempty"` // loaded acts absent from the portal's list
	New       map[string]string `json:"new,omitempty"`      // listed codes that are not loaded: hash to title
	Embedded  int               `json:"embedded"`
	Fragments int               `json:"fragments"`
	Pending   int               `json:"pending"`
}

// Update loads current redactions of acts and embeds what changed. An act that
// fails keeps its previous text and does not stop the others.
func (b *Builder) Update(ctx context.Context, force, skipVectors bool) (Report, error) {
	var report Report
	documents, err := b.documents(ctx)
	if err != nil {
		return report, err
	}
	b.compareCatalog(ctx, documents, &report)

	type fetched struct {
		redaction pravo.Redaction
		parsed    *act.Act // nil when the loaded text is still current
		err       error
	}
	results := make([]fetched, len(documents))
	var group errgroup.Group
	group.SetLimit(portalRequests)
	for i, d := range documents {
		group.Go(func() error {
			r := &results[i]
			if r.redaction, r.err = b.Portal.Current(ctx, d.Hash); r.err != nil {
				return nil
			}
			if r.redaction.ID == d.Redaction && d.Parser == act.Version {
				return nil
			}
			b.progress("%s: loading the redaction of %s", d.Code, r.redaction.Date)
			raw, err := corpus.Fetch(ctx, b.Portal, b.raw(), d.Code, r.redaction)
			if err != nil {
				r.err = err
				return nil
			}
			parsed, err := act.Parse(raw.Text, raw.Contents)
			r.parsed, r.err = &parsed, err
			return nil
		})
	}
	_ = group.Wait() // failures are kept per act
	if ctx.Err() != nil {
		return report, ctx.Err()
	}

	now := b.Now().Format(time.RFC3339)
	for i, d := range documents {
		r := results[i]
		if r.err == nil && r.parsed != nil && !force {
			r.err = plausible(d, *r.parsed)
		}
		if r.err != nil {
			report.Failed = append(report.Failed, Failure{d.Code, r.err.Error()})
			continue
		}
		if r.parsed == nil {
			if err := b.db.Checked(ctx, d.Code, r.redaction.Next, now); err != nil {
				return report, err
			}
			report.Unchanged++
			continue
		}
		changes, err := b.db.Replace(ctx, d, store.Loaded{
			Redaction: r.redaction.ID, RedactionDate: r.redaction.Date, NextDate: r.redaction.Next,
			CheckedAt: now, Parser: act.Version,
		}, Model.File, *r.parsed)
		if err != nil {
			return report, fmt.Errorf("save %s: %w", d.Code, err)
		}
		if err := corpus.Prune(b.raw(), d.Code, r.redaction); err != nil {
			return report, err
		}
		report.Updated = append(report.Updated, Update{d.Code, d.RedactionDate, r.redaction.Date, len(r.parsed.Articles), changes})
	}
	if !skipVectors {
		if report.Embedded, err = b.Embed(ctx); err != nil {
			return report, err
		}
	}
	report.Fragments, report.Pending, err = b.db.Embeddings(ctx)
	return report, err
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

// compareCatalog notices codes that were adopted or replaced. The list only
// informs, so its failure is not an error.
func (b *Builder) compareCatalog(ctx context.Context, documents []store.Document, report *Report) {
	listed, err := b.Portal.Catalog(ctx)
	if err != nil {
		b.progress("cannot compare with the portal's list: %v", err)
		return
	}
	for _, d := range documents {
		if _, ok := listed[d.Hash]; !ok {
			report.Unlisted = append(report.Unlisted, d.Code)
		}
		delete(listed, d.Hash)
	}
	report.New = listed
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
	return done, b.db.PruneVectors(ctx)
}

func (b *Builder) saveModel(ctx context.Context) error {
	return b.db.SetModel(ctx, Model)
}

// Add registers an act; the next update loads it.
func (b *Builder) Add(ctx context.Context, code, name, hash string) error {
	if _, err := b.documents(ctx); err != nil {
		return err
	}
	if _, err := b.Portal.Current(ctx, hash); err != nil {
		return fmt.Errorf("the portal does not serve %s: %w", hash, err)
	}
	return b.db.AddDocument(ctx, code, name, hash)
}

// Remove deletes an act and its text.
func (b *Builder) Remove(ctx context.Context, code string) error {
	return b.db.RemoveDocument(ctx, code)
}

func (b *Builder) raw() string { return filepath.Join(b.Dir, "raw") }

func (b *Builder) progress(format string, args ...any) {
	_, _ = fmt.Fprintf(b.Progress, format+"\n", args...)
}
