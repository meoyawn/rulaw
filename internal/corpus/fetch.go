// Package corpus keeps downloaded redactions on disk.
package corpus

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/meoyawn/rulaw/internal/pravo"
)

// Raw is one downloaded redaction exactly as the portal returned it.
type Raw struct {
	Text     []byte
	Contents []byte
}

const (
	textSuffix     = ".text.json"
	contentsSuffix = ".contents.json"
)

// Fetch returns a redaction, downloading only files that dir does not hold yet.
func Fetch(ctx context.Context, client *pravo.Client, dir, code string, redaction pravo.Redaction) (Raw, error) {
	prefix := filepath.Join(dir, fmt.Sprintf("%s-%s-%d", code, strings.ReplaceAll(redaction.Date, "-", ""), redaction.ID))
	text, err := cached(prefix+textSuffix, func() ([]byte, error) { return client.Text(ctx, redaction.ID) })
	if err != nil {
		return Raw{}, fmt.Errorf("text: %w", err)
	}
	contents, err := cached(prefix+contentsSuffix, func() ([]byte, error) { return client.Contents(ctx, redaction.ID) })
	if err != nil {
		return Raw{}, fmt.Errorf("contents: %w", err)
	}
	return Raw{Text: text, Contents: contents}, nil
}

// Prune deletes cached redactions of an act other than the loaded one.
func Prune(dir, code string, redaction pravo.Redaction) error {
	keep := fmt.Sprintf("-%d.", redaction.ID)
	for _, suffix := range []string{textSuffix, contentsSuffix} {
		// Dates have a fixed width, so ГК-1 does not match a code like ГК-10.
		files, err := filepath.Glob(filepath.Join(dir, code+"-????????-*"+suffix))
		if err != nil {
			return err
		}
		for _, file := range files {
			if strings.Contains(filepath.Base(file), keep) {
				continue
			}
			if err := os.Remove(file); err != nil {
				return err
			}
		}
	}
	return nil
}

func cached(path string, download func() ([]byte, error)) ([]byte, error) {
	body, err := os.ReadFile(path)
	if err == nil || !errors.Is(err, fs.ErrNotExist) {
		return body, err
	}
	if body, err = download(); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	// Rename keeps an interrupted download from looking complete.
	partial := path + ".part"
	if err := os.WriteFile(partial, body, 0o644); err != nil {
		return nil, err
	}
	return body, os.Rename(partial, path)
}
