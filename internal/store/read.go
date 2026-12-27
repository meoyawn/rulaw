package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/meoyawn/rulaw/internal/act"
)

// Article is a stored article with its act.
type Article struct {
	ID       int64
	Document string
	act.Article
}

// Heading is an article without its text.
type Heading struct {
	Number, Title string
	Path          []string
	Repealed      bool
}

// Chunk is a stored fragment.
type Chunk struct {
	ID       int64
	Article  int64
	From, To string
	Text     string
}

// Articles finds an act's articles by number. A repealed article may share its
// number with a live one; the live one comes first.
func (db *DB) Articles(ctx context.Context, document, number string) ([]Article, error) {
	return db.articles(ctx, `document IS ? AND number IS ? ORDER BY repealed, position`, document, number)
}

// ArticleByID returns one article.
func (db *DB) ArticleByID(ctx context.Context, id int64) (Article, error) {
	found, err := db.articles(ctx, `id IS ?`, id)
	if err != nil {
		return Article{}, err
	}
	if len(found) != 1 {
		return Article{}, fmt.Errorf("article id %d: %d rows, want 1", id, len(found))
	}
	return found[0], nil
}

func (db *DB) articles(ctx context.Context, where string, args ...any) ([]Article, error) {
	return query(ctx, db.sql, func(scan func(...any) error) (a Article, err error) {
		var path, parts, notes string
		if err := scan(&a.ID, &a.Document, &a.Number, &a.Title, &path, &a.Repealed, &parts, &notes); err != nil {
			return a, err
		}
		return a, cmp.Or(decode(path, &a.Path), decode(parts, &a.Parts), decode(notes, &a.Notes))
	}, `SELECT id, document, number, title, path, repealed, parts, notes FROM articles WHERE `+where, args...)
}

// Headings lists an act's articles in order.
func (db *DB) Headings(ctx context.Context, document string) ([]Heading, error) {
	return query(ctx, db.sql, func(scan func(...any) error) (h Heading, err error) {
		var path string
		if err := scan(&h.Number, &h.Title, &path, &h.Repealed); err != nil {
			return h, err
		}
		return h, decode(path, &h.Path)
	}, `SELECT number, title, path, repealed FROM articles WHERE document IS ? ORDER BY position`, document)
}

// ChunkByID returns one fragment.
func (db *DB) ChunkByID(ctx context.Context, id int64) (c Chunk, err error) {
	err = db.sql.QueryRowContext(ctx, `SELECT id, article, first_part, last_part, text FROM chunks WHERE id IS ?`, id).
		Scan(&c.ID, &c.Article, &c.From, &c.To, &c.Text)
	return c, err
}

// Match is a fragment found by one of the searches, best first.
type Match struct {
	Chunk, Article int64
	Score          float64 // higher is better
}

// headingWeight makes a hit in the article's heading count more than in its text.
const headingWeight = 3.0

// MatchWords ranks fragments for a full-text expression. No documents means all.
func (db *DB) MatchWords(ctx context.Context, expression string, documents []string, limit int) ([]Match, error) {
	if expression == "" {
		return nil, nil
	}
	return query(ctx, db.sql, func(scan func(...any) error) (m Match, err error) {
		err = scan(&m.Chunk, &m.Article, &m.Score)
		return m, err
	}, `SELECT c.id, c.article, -bm25(words, ?, 1.0) score
		FROM words JOIN chunks c ON c.id IS words.rowid JOIN articles a ON a.id IS c.article
		WHERE words MATCH ? AND (? OR a.document IN (SELECT value FROM json_each(?)))
		ORDER BY score DESC, c.id LIMIT ?`, headingWeight, expression, len(documents) == 0, encode(documents), limit)
}

// MatchVector ranks fragments by cosine similarity to a normalized vector.
func (db *DB) MatchVector(ctx context.Context, vector []float32, documents []string, limit int) ([]Match, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT c.id, c.article, v.vector
		FROM chunks c JOIN vectors v ON v.input IS c.input JOIN articles a ON a.id IS c.article
		WHERE ? OR a.document IN (SELECT value FROM json_each(?))`, len(documents) == 0, encode(documents))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var matches []Match
	var packed sql.RawBytes // no copy: a scan reads hundreds of megabytes
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.Chunk, &m.Article, &packed); err != nil {
			return nil, err
		}
		if len(packed) != 4*len(vector) {
			return nil, fmt.Errorf("fragment %d has a vector of %d numbers, the question has %d: run rulaw-build update", m.Chunk, len(packed)/4, len(vector))
		}
		m.Score = float64(dot(vector, packed))
		matches = append(matches, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(matches, func(a, b Match) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Chunk, b.Chunk))
	})
	return matches[:min(limit, len(matches))], nil
}

func dot(v []float32, packed []byte) float32 {
	var a, b, c, d float32
	for len(v) >= 4 && len(packed) >= 16 {
		a += v[0] * math.Float32frombits(binary.LittleEndian.Uint32(packed))
		b += v[1] * math.Float32frombits(binary.LittleEndian.Uint32(packed[4:]))
		c += v[2] * math.Float32frombits(binary.LittleEndian.Uint32(packed[8:]))
		d += v[3] * math.Float32frombits(binary.LittleEndian.Uint32(packed[12:]))
		v, packed = v[4:], packed[16:]
	}
	for i, x := range v {
		a += x * math.Float32frombits(binary.LittleEndian.Uint32(packed[4*i:]))
	}
	return a + b + c + d
}

var digits = regexp.MustCompile(`\d+`)

// CompareNumbers orders article numbers: 12.9 before 12.21, 158 before 158.1.
func CompareNumbers(a, b string) int {
	left, right := digits.FindAllString(a, -1), digits.FindAllString(b, -1)
	return cmp.Or(slices.CompareFunc(left, right, func(x, y string) int {
		m, _ := strconv.Atoi(x)
		n, _ := strconv.Atoi(y)
		return cmp.Compare(m, n)
	}), strings.Compare(a, b))
}

func decode(body string, into any) error {
	if err := json.Unmarshal([]byte(body), into); err != nil {
		return fmt.Errorf("decode stored %T: %w", into, err)
	}
	return nil
}
