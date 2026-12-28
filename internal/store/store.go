// Package store keeps parsed acts, search terms and vectors in one SQLite
// file. rulaw-build writes it, rulaw only reads it: everything the reader
// needs to know about acts, dates and the model comes from this file.
package store

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/tailscale/sqlite"

	"github.com/meoyawn/rulaw/internal/embed"
	_ "github.com/meoyawn/rulaw/internal/vec1" // search by vectors
)

// Schema changes whenever an older reader would misread the file.
const Schema = 2

// The table meaning keeps the vectors under the row numbers of the table
// vectors. An input names its act, so a vector belongs to one document.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT, WITHOUT ROWID;
CREATE TABLE IF NOT EXISTS documents(
	code TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	hash TEXT NOT NULL UNIQUE,
	position INTEGER NOT NULL,
	redaction INTEGER,
	redaction_date TEXT,
	next_date TEXT,
	checked_at TEXT,
	parser INTEGER
) STRICT;
CREATE TABLE IF NOT EXISTS articles(
	id INTEGER PRIMARY KEY,
	document TEXT NOT NULL REFERENCES documents(code) ON DELETE CASCADE,
	position INTEGER NOT NULL,
	number TEXT NOT NULL,
	title TEXT NOT NULL,
	path TEXT NOT NULL,
	repealed INTEGER NOT NULL,
	parts TEXT NOT NULL,
	notes TEXT NOT NULL
) STRICT;
CREATE INDEX IF NOT EXISTS articles_number ON articles(document, number);
CREATE TABLE IF NOT EXISTS chunks(
	id INTEGER PRIMARY KEY,
	article INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
	first_part TEXT NOT NULL,
	last_part TEXT NOT NULL,
	text TEXT NOT NULL,
	input BLOB NOT NULL
) STRICT;
CREATE INDEX IF NOT EXISTS chunks_article ON chunks(article);
CREATE INDEX IF NOT EXISTS chunks_input ON chunks(input);
CREATE TABLE IF NOT EXISTS vectors(id INTEGER PRIMARY KEY, input BLOB NOT NULL UNIQUE) STRICT;
CREATE VIRTUAL TABLE IF NOT EXISTS words USING fts5(
	heading, body, content='', contentless_delete=1, tokenize="unicode61 remove_diacritics 0 tokenchars '.-'"
);
CREATE VIRTUAL TABLE IF NOT EXISTS meaning USING vec1(vector, document);`

// ErrMissing means that no database has been built yet.
var ErrMissing = errors.New("knowledge base not found")

// DB is an open knowledge base.
type DB struct{ sql *sql.DB }

// Document is one act and the redaction currently loaded.
type Document struct {
	Code, Name, Hash string
	Redaction        int64
	RedactionDate    string // YYYY-MM-DD
	NextDate         string // YYYY-MM-DD of the next known redaction, if any
	CheckedAt        string // RFC 3339
	Parser           int
	Articles         int
	Repealed         int
}

// Create opens the database for writing and creates it if needed.
func Create(ctx context.Context, path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := open(ctx, path, "rwc")
	if err != nil {
		return nil, err
	}
	version, err := db.Meta(ctx, "schema")
	if err == nil && version != "" && version != strconv.Itoa(Schema) {
		_ = db.Close()
		return nil, fmt.Errorf("%s has schema %s, this rulaw-build writes schema %d: move the file away and rebuild", path, version, Schema)
	}
	if err := db.script(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return db, db.SetMeta(ctx, "schema", strconv.Itoa(Schema))
}

// script runs several statements.
func (db *DB) script(ctx context.Context, statements string) error {
	conn, err := db.sql.Conn(ctx)
	if err != nil {
		return err
	}
	return errors.Join(sqlite.ExecScript(conn, statements), conn.Close())
}

// Open opens an existing database for reading only. All reads see one snapshot,
// even if rulaw-build replaces an act between them.
func Open(ctx context.Context, path string) (*DB, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w at %s: run rulaw-build update", ErrMissing, path)
	}
	db, err := open(ctx, path, "ro")
	if err != nil {
		return nil, err
	}
	db.sql.SetMaxOpenConns(1)
	if _, err := db.sql.ExecContext(ctx, "BEGIN"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	version, err := db.Meta(ctx, "schema")
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if version != strconv.Itoa(Schema) {
		_ = db.Close()
		return nil, fmt.Errorf("%s has schema %q, this rulaw reads schema %d: install matching rulaw and rulaw-build", path, version, Schema)
	}
	return db, nil
}

func open(ctx context.Context, path, mode string) (*DB, error) {
	settings := "PRAGMA busy_timeout=10000; PRAGMA foreign_keys=1; PRAGMA mmap_size=1073741824;"
	if mode != "ro" {
		settings += "PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL;"
	}
	source := url.URL{Scheme: "file", Path: path, RawQuery: url.Values{"mode": {mode}}.Encode()}
	handle := sql.OpenDB(sqlite.Connector(source.String(), func(_ context.Context, conn driver.ConnPrepareContext) error {
		return sqlite.ExecScript(conn.(sqlite.SQLConn), settings)
	}, nil))
	if err := handle.PingContext(ctx); err != nil {
		_ = handle.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return &DB{handle}, nil
}

// Close releases the database.
func (db *DB) Close() error { return db.sql.Close() }

// Meta returns a setting, or an empty string if it is not set.
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var value string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key IS ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

// SetMeta saves a setting.
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// Documents lists acts in display order.
func (db *DB) Documents(ctx context.Context) ([]Document, error) {
	return query(ctx, db.sql, func(scan func(...any) error) (d Document, err error) {
		err = scan(&d.Code, &d.Name, &d.Hash, &d.Redaction, &d.RedactionDate, &d.NextDate, &d.CheckedAt, &d.Parser, &d.Articles, &d.Repealed)
		return d, err
	}, `SELECT code, name, hash, ifnull(redaction, 0), ifnull(redaction_date, ''), ifnull(next_date, ''),
		ifnull(checked_at, ''), ifnull(parser, 0), count(a.id), ifnull(sum(a.repealed), 0)
		FROM documents LEFT JOIN articles a ON a.document IS code GROUP BY code ORDER BY documents.position`)
}

// Embeddings counts fragments and those that still lack a vector.
func (db *DB) Embeddings(ctx context.Context) (total, pending int, err error) {
	err = db.sql.QueryRowContext(ctx, `SELECT count(*), count(*) FILTER (WHERE v.id IS NULL)
		FROM chunks c LEFT JOIN vectors v ON v.input IS c.input`).Scan(&total, &pending)
	return total, pending, err
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func query[T any](ctx context.Context, q queryer, read func(scan func(...any) error) (T, error), statement string, args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []T
	for rows.Next() {
		item, err := read(rows.Scan)
		if err != nil {
			return nil, err
		}
		all = append(all, item)
	}
	return all, rows.Err()
}

func encode(v any) string {
	body, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Errorf("encode %T: %w", v, err)) // only strings and slices of them
	}
	return string(body)
}

const modelKey = "model"

// SetModel records how the vectors are made, for the reader to embed
// questions the same way.
func (db *DB) SetModel(ctx context.Context, model embed.Model) error {
	return db.SetMeta(ctx, modelKey, encode(model))
}

// Model returns how the vectors are made.
func (db *DB) Model(ctx context.Context) (model embed.Model, err error) {
	body, err := db.Meta(ctx, modelKey)
	if err != nil {
		return model, err
	}
	if body == "" {
		return model, errors.New("the knowledge base has no vectors yet: run rulaw-build update")
	}
	return model, decode(body, &model)
}
