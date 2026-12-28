// Command corpus measures word search over every text in laws/, without a
// model or a prepared knowledge base. Run it from the project root:
// go run ./eval/corpus
package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/tailscale/sqlite"
	_ "github.com/tailscale/sqlite/cgoregister"
	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/words"
)

//go:embed questions.json
var questionsJSON []byte

type question struct {
	Level    string   `json:"level"`
	Question string   `json:"question"`
	Queries  []string `json:"queries"` // written by a model that saw only the question
	Answer   struct {
		Act     string `json:"act"`     // the beginning of the path inside laws/
		Article string `json:"article"` // number of the article or of the point
		Quote   string `json:"quote"`
	} `json:"answer"`

	unit int
}

// unit is an article, or a numbered point of an act that has no articles.
type unit struct {
	file, number string
	article      act.Article
	heading      string
}

const (
	depth         = 400 // fragments read for one query
	headingWeight = 3.0 // the same as in internal/store
	fusion        = 60  // the usual constant of reciprocal rank fusion
)

func main() {
	verbose := flag.Bool("v", false, "print the rank of every question")
	dir := flag.String("laws", "laws", "folder with texts")
	flag.Parse()
	if err := run(context.Background(), *dir, *verbose); err != nil {
		fmt.Fprintln(os.Stderr, "corpus:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dir string, verbose bool) error {
	started := time.Now()
	files, units, err := read(dir)
	if err != nil {
		return err
	}
	questions, err := load(units)
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "rulaw-corpus-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(temp) }()
	db := sql.OpenDB(sqlite.Connector("file:"+filepath.Join(temp, "words.db"), func(_ context.Context, conn driver.ConnPrepareContext) error {
		return sqlite.ExecScript(conn.(sqlite.SQLConn), "PRAGMA journal_mode=OFF; PRAGMA synchronous=OFF; PRAGMA mmap_size=4294967296;")
	}, nil))
	defer func() { _ = db.Close() }()
	fragments, err := index(ctx, db, units)
	if err != nil {
		return err
	}
	fmt.Printf("%d acts, %d articles and points, %d fragments, indexed in %s\n", files, len(units), len(fragments), time.Since(started).Round(time.Second))

	started = time.Now()
	names := []string{"question as asked", "1 rewritten query", "3 rewritten, fused", "1 rewritten, by level"}
	ranks := make([][4]int, len(questions))
	searches, ctx := errgroup.WithContext(ctx)
	searches.SetLimit(runtime.NumCPU())
	for i, q := range questions {
		searches.Go(func() error {
			everywhere := span{1, len(fragments)}
			asked, err := search(ctx, db, fragments, q.Question, everywhere)
			if err != nil {
				return err
			}
			var rewritten [][]int
			for _, text := range q.Queries {
				found, err := search(ctx, db, fragments, text, everywhere)
				if err != nil {
					return err
				}
				rewritten = append(rewritten, found)
			}
			// An assistant can search Russia, Tatarstan and Kazan one by one and
			// read the best of each: then only the act's own level competes.
			level, err := search(ctx, db, fragments, q.Queries[0], levelSpan(units, fragments, q.unit))
			if err != nil {
				return err
			}
			for j, found := range [][]int{asked, rewritten[0], fuse(rewritten), level} {
				ranks[i][j] = 1 + slices.Index(found, q.unit)
			}
			return nil
		})
	}
	if err := searches.Wait(); err != nil {
		return err
	}
	fmt.Printf("%d questions, %s\n\n", len(questions), time.Since(started).Round(time.Second))
	levels := []string{""}
	for _, q := range questions {
		if !slices.Contains(levels, q.Level) {
			levels = append(levels, q.Level)
		}
	}
	for _, level := range levels {
		for j, name := range names {
			total, first, top3, top8, top20 := 0, 0, 0, 0, 0
			for i, q := range questions {
				if level != "" && q.Level != level {
					continue
				}
				total++
				r := ranks[i][j]
				first += within(r, 1)
				top3 += within(r, 3)
				top8 += within(r, 8)
				top20 += within(r, 20)
			}
			title := level
			if title == "" {
				title = "all"
			}
			fmt.Printf("%-12s %-22s first %3d  top3 %3d  top8 %3d  top20 %3d  of %d\n", title, name, first, top3, top8, top20, total)
		}
	}
	if verbose {
		fmt.Printf("\nranks by %s; 0 = not found\n", strings.Join(names, ", "))
		for i, q := range questions {
			fmt.Printf("%3d %3d %3d %3d  %s [%s, %s]\n", ranks[i][0], ranks[i][1], ranks[i][2], ranks[i][3], q.Question, q.Answer.Act, q.Answer.Article)
		}
	}
	return nil
}

func within(rank, limit int) int {
	if rank > 0 && rank <= limit {
		return 1
	}
	return 0
}

// read splits every act into articles and points.
func read(dir string) (files int, _ []unit, _ error) {
	var paths []string
	for _, level := range []string{"Россия", "Татарстан", "Казань"} {
		if err := filepath.WalkDir(filepath.Join(dir, level), func(path string, _ fs.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(path, ".md") {
				paths = append(paths, path)
			}
			return err
		}); err != nil {
			return 0, nil, err
		}
	}
	split := make([][]unit, len(paths))
	var readers errgroup.Group
	readers.SetLimit(runtime.NumCPU())
	for i, path := range paths {
		readers.Go(func() error {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			name, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			split[i] = divide(filepath.ToSlash(name), string(content))
			return nil
		})
	}
	err := readers.Wait()
	return len(paths), slices.Concat(split...), err
}

var (
	heading = regexp.MustCompile(`^(#{1,6}) (.+)$`)
	article = regexp.MustCompile(`^(?i:статья)\s+(\d+(?:[.\-]\d+)*)\.?\s*(.*)$`)
	point   = regexp.MustCompile(`^(\d{1,3})\.(?:\d|\s)`)
	field   = regexp.MustCompile(`(?m)^(?:о чём|акт|название): (.+)$`)
)

func divide(file, content string) []unit {
	head, body, _ := strings.Cut(strings.TrimPrefix(content, "---\n"), "\n---\n")
	var about []string
	for _, m := range field.FindAllStringSubmatch(head, -1) {
		if !slices.Contains(about, m[1]) {
			about = append(about, m[1])
		}
	}
	document := strings.Join(about, ". ")
	var units []unit
	var path [7]string // open headings by level
	open := unit{file: file}
	inArticle := false
	next := func(number, title string) {
		if len(open.article.Parts) > 0 {
			open.heading = open.article.Header(document)
			units = append(units, open)
		}
		open = unit{file: file, number: number, article: act.Article{Number: number, Title: title}}
		for _, p := range path {
			if p != "" {
				open.article.Path = append(open.article.Path, p)
			}
		}
	}
	for paragraph := range strings.SplitSeq(body, "\n") {
		if paragraph = strings.TrimSpace(paragraph); paragraph == "" {
			continue
		}
		if m := heading.FindStringSubmatch(paragraph); m != nil {
			level := len(m[1])
			clear(path[level:])
			if a := article.FindStringSubmatch(m[2]); a != nil {
				next(a[1], a[2])
				inArticle = true
			} else {
				path[level] = m[2]
				next("", "")
				inArticle = false
			}
			continue
		}
		if m := point.FindStringSubmatch(paragraph); m != nil && !inArticle && m[1] != open.number {
			next(m[1], "")
		}
		open.article.Parts = append(open.article.Parts, act.Part{Paragraphs: []string{paragraph}})
	}
	next("", "")
	return units
}

// load finds the right articles and checks that each still says what the
// question was written about.
func load(units []unit) ([]question, error) {
	var questions []question
	if err := json.Unmarshal(questionsJSON, &questions); err != nil {
		panic(fmt.Errorf("embedded questions.json: %w", err))
	}
	var problems []error
	for i := range questions {
		answer := questions[i].Answer
		questions[i].unit = slices.IndexFunc(units, func(u unit) bool {
			return u.number == answer.Article && strings.HasPrefix(u.file, answer.Act) && strings.Contains(text(u), answer.Quote)
		})
		if questions[i].unit < 0 {
			problems = append(problems, fmt.Errorf("%s, %s does not say %q", answer.Act, answer.Article, answer.Quote))
		}
	}
	return questions, errors.Join(problems...)
}

func text(u unit) string {
	var all []string
	for _, p := range u.article.Parts {
		all = append(all, p.Paragraphs...)
	}
	return strings.Join(all, "\n")
}

// index fills the full-text table and returns the unit of every fragment. Rows
// are numbered from one.
func index(ctx context.Context, db *sql.DB, units []unit) ([]int, error) {
	type row struct{ heading, body string }
	const batch = 2000
	if _, err := db.ExecContext(ctx, `CREATE VIRTUAL TABLE words USING fts5(
		heading, body, content='', tokenize="unicode61 remove_diacritics 0 tokenchars '.-'")`); err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	insert, err := tx.PrepareContext(ctx, `INSERT INTO words(rowid, heading, body) VALUES (?, ?, ?)`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = insert.Close() }()
	var fragments []int
	for start := 0; start < len(units); start += batch {
		part := units[start:min(start+batch, len(units))]
		rows := make([][]row, len(part))
		var stemmers errgroup.Group
		stemmers.SetLimit(runtime.NumCPU())
		for i, u := range part {
			stemmers.Go(func() error {
				title := words.Index(u.heading)
				for _, c := range u.article.Chunks() {
					rows[i] = append(rows[i], row{title, words.Index(c.Text)})
				}
				return nil
			})
		}
		if err := stemmers.Wait(); err != nil {
			return nil, err
		}
		for i := range rows {
			for _, r := range rows[i] {
				fragments = append(fragments, start+i)
				if _, err := insert.ExecContext(ctx, len(fragments), r.heading, r.body); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	// One merged index answers much faster than the pieces left by inserts.
	_, err = db.ExecContext(ctx, `INSERT INTO words(words) VALUES ('optimize')`)
	return fragments, err
}

// span is a range of fragments, both ends included.
type span struct{ from, to int }

// levelSpan covers the level of a unit: texts are read level by level.
func levelSpan(units []unit, fragments []int, of int) span {
	level, _, _ := strings.Cut(units[of].file, "/")
	same := func(u int) bool { return strings.HasPrefix(units[u].file, level+"/") }
	from := slices.IndexFunc(fragments, same)
	to := from
	for to < len(fragments) && same(fragments[to]) {
		to++
	}
	return span{from + 1, to}
}

// search returns units, the best first.
func search(ctx context.Context, db *sql.DB, fragments []int, question string, in span) ([]int, error) {
	rows, err := db.QueryContext(ctx, `SELECT rowid FROM words WHERE words MATCH ? AND rowid BETWEEN ? AND ?
		ORDER BY bm25(words, ?, 1.0), rowid LIMIT ?`, words.Query(question), in.from, in.to, headingWeight, depth)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var found []int
	met := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if u := fragments[id-1]; !met[u] {
			met[u] = true
			found = append(found, u)
		}
	}
	return found, rows.Err()
}

func fuse(lists [][]int) []int {
	score := map[int]float64{}
	var all []int
	for _, list := range lists {
		for rank, u := range list {
			if _, met := score[u]; !met {
				all = append(all, u)
			}
			score[u] += 1 / float64(fusion+rank+1)
		}
	}
	slices.SortStableFunc(all, func(a, b int) int {
		switch {
		case score[a] > score[b]:
			return -1
		case score[a] < score[b]:
			return 1
		}
		return a - b
	})
	return all
}
