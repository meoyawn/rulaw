// Package search finds articles by meaning and by words.
package search

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/meoyawn/rulaw/internal/store"
	"github.com/meoyawn/rulaw/internal/words"
)

const (
	hybridMode  = "hybrid"
	wordsMode   = "words"
	meaningMode = "meaning"
)

// Mode selects the searches that take part.
type Mode struct{ value string }

// Hybrid fuses both searches.
func Hybrid() Mode { return Mode{hybridMode} }

// Words uses only the full-text search.
func Words() Mode { return Mode{wordsMode} }

// Meaning uses only the vectors.
func Meaning() Mode { return Mode{meaningMode} }

// NewModeFromValue parses a mode name.
func NewModeFromValue(value string) (Mode, error) {
	switch value {
	case hybridMode, wordsMode, meaningMode:
		return Mode{value}, nil
	}
	return Mode{}, fmt.Errorf("mode %q: want %s, %s or %s", value, hybridMode, wordsMode, meaningMode)
}

// Embedder turns a question into a normalized vector.
type Embedder interface {
	Question(ctx context.Context, text string) ([]float32, error)
}

// Request is one search.
type Request struct {
	Question  string   // natural language, searched by meaning
	Keywords  string   // searched by words; empty means Question
	Documents []string // act codes; empty means all
	Mode      Mode
	Limit     int // articles
}

// Hit is a found article with its best fragments.
type Hit struct {
	Article int64
	Chunks  []int64 // best first, at most fragmentsPerHit
}

// Result lists hits, best first.
type Result struct {
	Hits []Hit
	// MeaningError tells why a hybrid search had to do without vectors.
	MeaningError error
}

const (
	depth           = 200 // fragments taken from each search
	rankConstant    = 10  // of Reciprocal Rank Fusion
	fragmentsPerHit = 2

	// Everyday questions share few words with the law. On the tuning questions
	// of eval any larger weight for the words of the question itself pushed
	// right articles down.
	questionWeight = 0.1
	// Words chosen for the search count more: the best two articles found only
	// by them get into the first eight, below the best five found by meaning.
	keywordsWeight = 0.7
)

// ranking is the outcome of one search with its weight in the fusion.
type ranking struct {
	matches []store.Match
	weight  float64
}

// Run searches the knowledge base. A hybrid search falls back to words when
// the model cannot run, and says so in the result.
func Run(ctx context.Context, db *store.DB, embedder Embedder, r Request) (Result, error) {
	var result Result
	var rankings []ranking
	if r.Mode != Words() {
		matches, err := byMeaning(ctx, db, embedder, r)
		switch {
		case err == nil:
			rankings = append(rankings, ranking{matches, 1})
		case r.Mode == Meaning() || ctx.Err() != nil:
			return result, err
		default:
			result.MeaningError = err
		}
	}
	if r.Mode != Meaning() {
		matches, err := db.MatchWords(ctx, words.Query(cmp.Or(r.Keywords, r.Question)), r.Documents, depth)
		if err != nil {
			return result, fmt.Errorf("search by words: %w", err)
		}
		weight := questionWeight
		if r.Keywords != "" {
			weight = keywordsWeight
		}
		rankings = append(rankings, ranking{matches, weight})
	}
	result.Hits = fuse(rankings, r.Limit)
	return result, nil
}

func byMeaning(ctx context.Context, db *store.DB, embedder Embedder, r Request) ([]store.Match, error) {
	vector, err := embedder.Question(ctx, r.Question)
	if err != nil {
		return nil, err
	}
	return db.MatchVector(ctx, vector, r.Documents, depth)
}

// fuse merges rankings of fragments into one ranking of articles. An article
// counts once per ranking, by its best fragment, so long ones gain nothing.
func fuse(rankings []ranking, limit int) []Hit {
	type entry struct {
		article int64
		score   float64
		chunks  map[int64]float64
	}
	entries := map[int64]*entry{}
	for _, list := range rankings {
		counted := map[int64]bool{}
		for i, m := range list.matches {
			e := entries[m.Article]
			if e == nil {
				e = &entry{article: m.Article, chunks: map[int64]float64{}}
				entries[m.Article] = e
			}
			if !counted[m.Article] {
				counted[m.Article] = true
				e.score += list.weight / float64(rankConstant+len(counted))
			}
			e.chunks[m.Chunk] += list.weight / float64(rankConstant+1+i)
		}
	}
	ranked := make([]*entry, 0, len(entries))
	for _, e := range entries {
		ranked = append(ranked, e)
	}
	slices.SortFunc(ranked, func(a, b *entry) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.article, b.article))
	})
	hits := make([]Hit, 0, min(limit, len(ranked)))
	for _, e := range ranked[:min(limit, len(ranked))] {
		hit := Hit{Article: e.article}
		for chunk := range e.chunks {
			hit.Chunks = append(hit.Chunks, chunk)
		}
		slices.SortFunc(hit.Chunks, func(a, b int64) int {
			return cmp.Or(cmp.Compare(e.chunks[b], e.chunks[a]), cmp.Compare(a, b))
		})
		hit.Chunks = hit.Chunks[:min(fragmentsPerHit, len(hit.Chunks))]
		hits = append(hits, hit)
	}
	return hits
}
