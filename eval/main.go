// Command eval measures how well rulaw finds the right articles for everyday
// questions. Run it from the project root: go run ./eval
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/meoyawn/rulaw/internal/cite"
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/search"
	"github.com/meoyawn/rulaw/internal/store"
)

//go:embed questions.json
var questionsJSON []byte

type question struct {
	Question string `json:"question"`
	HeldOut  bool   `json:"held_out"` // never used for tuning
	Answers  []struct {
		Ref   string `json:"ref"`
		Quote string `json:"quote"` // words of the article that answer the question
	} `json:"answers"`

	articles []int64
	names    []string
}

const depth = 50

func main() {
	verbose := flag.Bool("v", false, "print the rank of every question")
	in := flag.String("only", "", "comma-separated codes: skip questions answered elsewhere")
	selected := flag.String("modes", "words,meaning,hybrid", "searches to compare")
	flag.Parse()
	if err := run(context.Background(), *verbose, *in, strings.Split(*selected, ",")); err != nil {
		fmt.Fprintln(os.Stderr, "eval:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, verbose bool, only string, selected []string) error {
	dir, err := home.Dir()
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, home.Database(dir))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	questions, err := load(ctx, db)
	if err != nil {
		return err
	}
	if only != "" {
		questions = slices.DeleteFunc(questions, func(q question) bool {
			return !slices.ContainsFunc(q.names, func(n string) bool { return slices.Contains(strings.Split(only, ","), n) })
		})
	}
	if _, pending, err := db.Embeddings(ctx); err != nil {
		return err
	} else if pending > 0 {
		fmt.Printf("%d fragments have no vectors yet, results by meaning are incomplete\n", pending)
	}
	model, err := db.Model(ctx)
	if err != nil {
		return err
	}
	embedder := embed.New(dir, model)
	defer embedder.Close()

	type namedMode struct {
		name string
		mode search.Mode
	}
	var modes []namedMode
	for _, name := range selected {
		mode, err := search.NewModeFromValue(name)
		if err != nil {
			return err
		}
		modes = append(modes, namedMode{name, mode})
	}
	ranks := map[string][]int{}
	for _, m := range modes {
		started := time.Now()
		for _, q := range questions {
			result, err := search.Run(ctx, db, embedder, search.Request{Question: q.Question, Mode: m.mode, Limit: depth})
			if err := errors.Join(err, result.MeaningError); err != nil {
				return err
			}
			ranks[m.name] = append(ranks[m.name], 1+slices.IndexFunc(result.Hits, func(h search.Hit) bool {
				return slices.Contains(q.articles, h.Article)
			}))
		}
		fmt.Printf("%-8s %s per question\n", m.name, (time.Since(started) / time.Duration(max(1, len(questions)))).Round(time.Millisecond))
	}
	for _, set := range []struct {
		name string
		keep func(question) bool
	}{
		{"tuning", func(q question) bool { return !q.HeldOut }},
		{"held out", func(q question) bool { return q.HeldOut }},
		{"all", func(question) bool { return true }},
	} {
		for _, m := range modes {
			var kept []int
			for i, q := range questions {
				if set.keep(q) {
					kept = append(kept, ranks[m.name][i])
				}
			}
			fmt.Printf("%-8s %-8s %s\n", set.name, m.name, summary(kept))
		}
	}
	if verbose {
		fmt.Printf("\nranks by %s; 0 = not in the first %d, * = held out\n", strings.Join(selected, ", "), depth)
		for i, q := range questions {
			mark := " "
			if q.HeldOut {
				mark = "*"
			}
			line := mark
			for _, m := range modes {
				line += fmt.Sprintf(" %3d", ranks[m.name][i])
			}
			var refs []string
			for _, a := range q.Answers {
				refs = append(refs, a.Ref)
			}
			fmt.Printf("%s  %s [%s]\n", line, q.Question, strings.Join(refs, ", "))
		}
	}
	return nil
}

// load resolves answers and checks that every quote is in the loaded text, so
// that a changed law cannot silently spoil the measurement.
func load(ctx context.Context, db *store.DB) ([]question, error) {
	var questions []question
	if err := json.Unmarshal(questionsJSON, &questions); err != nil {
		panic(fmt.Errorf("embedded questions.json: %w", err))
	}
	documents, err := db.Documents(ctx)
	if err != nil {
		return nil, err
	}
	var codes []string
	for _, d := range documents {
		codes = append(codes, d.Code)
	}
	var problems []error
	for i := range questions {
		q := &questions[i]
		for _, answer := range q.Answers {
			ref, err := cite.Parse(answer.Ref, codes)
			if err != nil {
				return nil, err
			}
			confirmed := false
			for _, code := range ref.Documents {
				articles, err := db.Articles(ctx, code, ref.Number)
				if err != nil {
					return nil, err
				}
				for _, a := range articles {
					if strings.Contains(strings.ToLower(a.Title+"\n"+a.Text()), strings.ToLower(answer.Quote)) {
						q.articles = append(q.articles, a.ID)
						q.names = append(q.names, code)
						confirmed = true
					}
				}
			}
			if !confirmed {
				problems = append(problems, fmt.Errorf("%s does not say %q", answer.Ref, answer.Quote))
			}
		}
	}
	return questions, errors.Join(problems...)
}

func summary(ranks []int) string {
	within := func(limit int) int {
		n := 0
		for _, r := range ranks {
			if r > 0 && r <= limit {
				n++
			}
		}
		return n
	}
	reciprocal := 0.0
	for _, r := range ranks {
		if r > 0 {
			reciprocal += 1 / float64(r)
		}
	}
	return fmt.Sprintf("first %2d  top3 %2d  top8 %2d  of %d  MRR %.2f", within(1), within(3), within(8), len(ranks), reciprocal/float64(max(1, len(ranks))))
}
