package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"slices"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/words"
)

// AddDocument registers an act to load. Its position follows existing ones.
func (db *DB) AddDocument(ctx context.Context, code, name, hash string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO documents(code, name, hash, position)
		VALUES(?, ?, ?, (SELECT ifnull(max(position), 0) + 1 FROM documents))`, code, name, hash)
	if err != nil {
		return fmt.Errorf("add document %s: %w", code, err)
	}
	return nil
}

// RemoveDocument deletes an act with everything built from it.
func (db *DB) RemoveDocument(ctx context.Context, code string) error {
	return db.transact(ctx, func(tx *sql.Tx) error {
		if err := clearDocument(ctx, tx, code); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `DELETE FROM documents WHERE code IS ?`, code)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			return fmt.Errorf("document %q is not in the knowledge base", code)
		}
		return nil
	})
}

// Loaded describes a redaction being written.
type Loaded struct {
	Redaction     int64
	RedactionDate string
	NextDate      string
	CheckedAt     string
	Parser        int
}

// Changes lists article numbers that differ from the previous redaction.
type Changes struct {
	Added   []string `json:"added,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Removed []string `json:"removed,omitempty"`
}

// Checked records that the portal still serves the loaded redaction.
func (db *DB) Checked(ctx context.Context, code, nextDate, at string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE documents SET next_date = nullif(?, ''), checked_at = ? WHERE code IS ?`, nextDate, at, code)
	return err
}

// Replace swaps an act's articles and fragments in one transaction, so that a
// reader sees either the old redaction or the new one.
func (db *DB) Replace(ctx context.Context, document Document, loaded Loaded, model string, parsed act.Act) (Changes, error) {
	var changes Changes
	err := db.transact(ctx, func(tx *sql.Tx) error {
		before, err := fingerprints(ctx, tx, document.Code)
		if err != nil {
			return err
		}
		if err := clearDocument(ctx, tx, document.Code); err != nil {
			return err
		}
		for i, article := range parsed.Articles {
			if err := insertArticle(ctx, tx, document, model, i, article); err != nil {
				return fmt.Errorf("%s, article %s: %w", document.Code, article.Number, err)
			}
		}
		after, err := fingerprints(ctx, tx, document.Code)
		if err != nil {
			return err
		}
		if len(before) > 0 {
			changes = compare(before, after)
		}
		_, err = tx.ExecContext(ctx, `UPDATE documents SET redaction = ?, redaction_date = ?, next_date = nullif(?, ''),
			checked_at = ?, parser = ? WHERE code IS ?`,
			loaded.Redaction, loaded.RedactionDate, loaded.NextDate, loaded.CheckedAt, loaded.Parser, document.Code)
		return err
	})
	return changes, err
}

func insertArticle(ctx context.Context, tx *sql.Tx, document Document, model string, position int, article act.Article) error {
	inserted, err := tx.ExecContext(ctx, `INSERT INTO articles(document, position, number, title, path, repealed, parts, notes)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?)`, document.Code, position, article.Number, article.Title,
		encode(article.Path), article.Repealed, encode(article.Parts), encode(article.Notes))
	if err != nil {
		return err
	}
	id, err := inserted.LastInsertId()
	if err != nil {
		return err
	}
	header := article.Header(document.Name)
	for _, chunk := range article.Chunks() {
		inserted, err := tx.ExecContext(ctx, `INSERT INTO chunks(article, first_part, last_part, text, input) VALUES(?, ?, ?, ?, ?)`,
			id, chunk.From, chunk.To, chunk.Text, inputKey(model, header+"\n"+chunk.Text))
		if err != nil {
			return err
		}
		row, err := inserted.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO words(rowid, heading, body) VALUES(?, ?, ?)`,
			row, words.Index(header), words.Index(chunk.Text)); err != nil {
			return err
		}
	}
	return nil
}

func clearDocument(ctx context.Context, tx *sql.Tx, code string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM words WHERE rowid IN
		(SELECT c.id FROM chunks c JOIN articles a ON a.id IS c.article WHERE a.document IS ?)`, code); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM articles WHERE document IS ?`, code)
	return err
}

// fingerprints maps an article number to its wording. Numbers may repeat when
// a repealed article shares one with a live article.
func fingerprints(ctx context.Context, tx *sql.Tx, code string) (map[string]string, error) {
	type entry struct{ number, body string }
	entries, err := query(ctx, tx, func(scan func(...any) error) (e entry, err error) {
		err = scan(&e.number, &e.body)
		return e, err
	}, `SELECT number, title || parts FROM articles WHERE document IS ? ORDER BY position`, code)
	if err != nil {
		return nil, err
	}
	bodies := make(map[string]string, len(entries))
	for _, e := range entries {
		bodies[e.number] += e.body
	}
	return bodies, nil
}

func compare(before, after map[string]string) Changes {
	var c Changes
	for number, body := range after {
		if old, ok := before[number]; !ok {
			c.Added = append(c.Added, number)
		} else if old != body {
			c.Changed = append(c.Changed, number)
		}
	}
	for number := range before {
		if _, ok := after[number]; !ok {
			c.Removed = append(c.Removed, number)
		}
	}
	for _, list := range [][]string{c.Added, c.Changed, c.Removed} {
		slices.SortFunc(list, CompareNumbers)
	}
	return c
}

func inputKey(model, input string) []byte {
	sum := sha256.Sum256([]byte(model + "\x00" + input))
	return sum[:]
}

// Pending is a fragment waiting for its vector.
type Pending struct {
	Key      []byte
	Document string
	Input    string
}

// PendingInputs returns up to limit fragments without vectors. Small acts go
// first: during a long first run more of them become searchable by meaning.
func (db *DB) PendingInputs(ctx context.Context, limit int) ([]Pending, error) {
	type row struct {
		pending  Pending
		name     string
		article  act.Article
		path     string
		fragment string
	}
	rows, err := query(ctx, db.sql, func(scan func(...any) error) (r row, err error) {
		err = scan(&r.pending.Key, &r.pending.Document, &r.name, &r.article.Number, &r.article.Title, &r.path, &r.fragment)
		return r, err
	}, `SELECT c.input, d.code, d.name, a.number, a.title, a.path, c.text
		FROM chunks c JOIN articles a ON a.id IS c.article JOIN documents d ON d.code IS a.document
		JOIN (SELECT document, sum(length(parts)) size FROM articles GROUP BY document) s ON s.document IS d.code
		WHERE NOT EXISTS (SELECT 1 FROM vectors v WHERE v.input IS c.input)
		ORDER BY s.size, d.position, c.id LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	var all []Pending
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[string(r.pending.Key)] {
			continue
		}
		seen[string(r.pending.Key)] = true
		if err := decode(r.path, &r.article.Path); err != nil {
			return nil, err
		}
		r.pending.Input = r.article.Header(r.name) + "\n" + r.fragment
		all = append(all, r.pending)
	}
	return all, nil
}

// SaveVectors stores normalized vectors for pending fragments.
func (db *DB) SaveVectors(ctx context.Context, batch []Pending, vectors [][]float32) error {
	return db.transact(ctx, func(tx *sql.Tx) error {
		for i, p := range batch {
			inserted, err := tx.ExecContext(ctx, `INSERT INTO vectors(input) VALUES(?)`, p.Key)
			if err != nil {
				return err
			}
			id, err := inserted.LastInsertId()
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO meaning(rowid, vector, document) VALUES(?, ?, ?)`,
				id, packVector(vectors[i]), p.Document); err != nil {
				return err
			}
		}
		return nil
	})
}

// PruneVectors deletes vectors that no fragment uses any more.
func (db *DB) PruneVectors(ctx context.Context) error {
	return db.transact(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM vectors WHERE NOT EXISTS (SELECT 1 FROM chunks c WHERE c.input IS vectors.input)`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM meaning WHERE rowid NOT IN (SELECT id FROM vectors)`)
		return err
	})
}

const indexKey = "vector_index"

// IndexVectors packs the vectors into an index that keeps one bit of every
// number. Without it a search reads all vectors in full: the result is the
// same, only slower. Vectors saved later join the index by themselves. This
// index learns nothing from the vectors but their length, so one is enough.
func (db *DB) IndexVectors(ctx context.Context) error {
	const parameters = `{"quantizer":"bq","distance":"cos"}`
	return db.transact(ctx, func(tx *sql.Tx) error {
		var built, count int
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM meta WHERE key IS ? AND value IS ?), (SELECT count(*) FROM vectors)`,
			indexKey, parameters).Scan(&built, &count); err != nil || built > 0 || count == 0 {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO meaning(cmd, arg) SELECT 'rebuild', vec1_train(vector, ?) FROM (SELECT vector FROM meaning LIMIT 1)`, parameters); err != nil {
			return fmt.Errorf("index vectors: %w", err)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO meta VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, indexKey, parameters)
		return err
	})
}

func (db *DB) transact(ctx context.Context, work func(*sql.Tx) error) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := work(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func packVector(v []float32) []byte {
	packed := make([]byte, 0, 4*len(v))
	for _, x := range v {
		packed = binary.LittleEndian.AppendUint32(packed, math.Float32bits(x))
	}
	return packed
}
