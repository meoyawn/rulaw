// Package laws keeps the texts of acts in a folder: the first step of the
// pipeline. Search bases are built from this folder and need no network.
package laws

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/sources"
)

// Act is what the folder knows about one text.
type Act struct {
	Topic     string   `json:"topic"`
	Label     string   `json:"label,omitempty"`
	Title     string   `json:"title,omitempty"`
	Number    string   `json:"number,omitempty"`
	Signed    string   `json:"signed,omitempty"` // date of the act itself
	Level     string   `json:"level"`
	Path      string   `json:"path"`   // file inside the folder
	Source    string   `json:"source"` // address the text came from
	Key       string   `json:"key"`    // changes when the source changes the text
	Date      string   `json:"date,omitempty"`
	Next      string   `json:"next,omitempty"`
	State     string   `json:"state,omitempty"`      // set when the act is no longer in force
	Missing   []string `json:"missing,omitempty"`    // amendments the source has not applied
	Appended  []string `json:"appended,omitempty"`   // amendments that stand at the end of the file
	Amendment []string `json:"amendments,omitempty"` // files with later amendments
	Scanned   bool     `json:"scanned,omitempty"`
	Tables    bool     `json:"tables,omitempty"` // restored from a PDF
	Reader    int      `json:"reader"`           // act.Version that made the text
	CheckedAt string   `json:"checked_at"`
}

// Manifest describes the folder for programs. Keys are addresses from the list of acts.
type Manifest struct {
	CheckedAt  string               `json:"checked_at"`
	Acts       map[string]Act       `json:"acts"`
	Amendments map[string]Amendment `json:"amendments,omitempty"` // published separately, by address
	Scanned    map[string]string    `json:"scanned,omitempty"`    // publication list to the date it is read up to
}

const (
	manifestFile = "manifest.json"
	contentsFile = "СОДЕРЖАНИЕ.md"
	contentsDir  = "Содержание"
	// Archive holds previous redactions under the same paths.
	Archive   = "Архив"
	extension = ".md"
	minKept   = 0.6 // share of the text that a new version must keep
	perHost   = 4   // simultaneous requests to one site
)

// Source gives texts and lists of official sites.
type Source interface {
	// Load returns the act at an address, or nil when its key is still have.
	Load(ctx context.Context, address, have string) (*sources.Text, error)
	PublishedSince(ctx context.Context, list, since, today string) ([]sources.Published, error)
	// Codes returns the official list of codes: hash to title.
	Codes(ctx context.Context) (map[string]string, error)
}

// Folder is the place of the texts.
type Folder struct {
	Dir      string
	Source   Source
	Lists    []List // official lists of new acts
	Progress io.Writer
	Now      func() time.Time
}

// Update is one act whose text changed.
type Update struct {
	Path     string `json:"path"`
	From     string `json:"from,omitempty"`
	To       string `json:"to,omitempty"`
	Archived string `json:"archived,omitempty"`
}

// Failure is an act that kept its previous text, if it had any.
type Failure struct {
	Topic   string `json:"topic"`
	Address string `json:"address"`
	Error   string `json:"error"`
	Kept    bool   `json:"kept"` // an earlier text stays in the folder
}

// Report sums up a run.
type Report struct {
	Added     int       `json:"added"`
	Updated   []Update  `json:"updated,omitempty"`
	Unchanged int       `json:"unchanged"`
	Removed   []string  `json:"removed,omitempty"` // texts moved to the archive because the list lost them
	Failed    []Failure `json:"failed,omitempty"`
	Outdated  []string  `json:"outdated,omitempty"` // texts without known later amendments
	New       []string  `json:"new,omitempty"`      // published acts that the list lacks
	Repealed  []string  `json:"repealed,omitempty"` // texts that are no longer in force
	Unlisted  []string  `json:"unlisted,omitempty"` // codes that left the portal's official page
	Total     int       `json:"total"`
}

// Fetch brings the folder in line with the list of acts.
func (f *Folder) Fetch(ctx context.Context, entries []catalog.Entry, force bool) (Report, error) {
	var report Report
	manifest, err := Load(f.Dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return report, err
	}
	if manifest.Acts == nil {
		manifest.Acts = map[string]Act{}
	}
	if err := f.dropUnlisted(entries, &manifest, &report); err != nil {
		return report, err
	}

	now := f.Now().Format(time.RFC3339)
	var mu sync.Mutex // guards report, manifest and files
	done := 0
	byHost := map[string][]catalog.Entry{}
	for _, e := range entries {
		u, err := url.Parse(e.Addresses[0])
		if err != nil {
			return report, fmt.Errorf("address of %q: %w", e.Topic, err)
		}
		byHost[u.Host] = append(byHost[u.Host], e)
	}
	var hosts errgroup.Group
	for _, group := range byHost {
		hosts.Go(func() error {
			var requests errgroup.Group
			requests.SetLimit(perHost)
			for _, e := range group {
				requests.Go(func() error {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					mu.Lock()
					old, known := manifest.Acts[e.Addresses[0]]
					mu.Unlock()
					text, source, err := f.load(ctx, e, old, known)

					mu.Lock()
					defer mu.Unlock()
					done++
					kept := known
					if err == nil && e.Official && (text == nil && old.State != "" || text != nil && text.State != "") {
						err = f.retire(e, old, known, &manifest, &report)
					} else if text != nil || err == nil { // a text may come without some amendments
						saved := f.keep(e, old, known, text, source, now, force, &manifest, &report)
						kept = known || saved == nil
						err = errors.Join(err, saved)
					}
					if ctx.Err() != nil {
						return ctx.Err()
					}
					if err != nil {
						f.progress("%s: %v", e.Path, err)
						report.Failed = append(report.Failed, Failure{e.Topic, e.Addresses[0], err.Error(), kept})
					}
					if done%50 == 0 {
						f.progress("%d of %d", done, len(entries))
						return f.save(manifest) // an interrupted run continues from here
					}
					return nil
				})
			}
			return requests.Wait()
		})
	}
	if err := errors.Join(hosts.Wait(), f.save(manifest)); err != nil {
		return report, err
	}
	if err := f.applyPublications(ctx, entries, &manifest, &report); ctx.Err() != nil {
		return report, errors.Join(ctx.Err(), f.save(manifest))
	} else if err != nil {
		report.Failed = append(report.Failed, Failure{Topic: "Новые публикации", Error: err.Error(), Kept: true})
	}
	manifest.CheckedAt = now
	report.Total = len(manifest.Acts)
	for _, a := range manifest.Acts {
		if a.State != "" {
			report.Repealed = append(report.Repealed, a.Path)
		}
	}
	slices.Sort(report.Repealed)
	slices.Sort(report.Removed)
	slices.SortFunc(report.Updated, func(a, b Update) int { return cmp.Compare(a.Path, b.Path) })
	return report, errors.Join(f.save(manifest), f.writeContents(manifest))
}

// load returns the text of an act together with the amendments that it lacks,
// or nil when the folder already has it. Both a text and an error mean that
// some amendments could not be read.
func (f *Folder) load(ctx context.Context, e catalog.Entry, old Act, known bool) (*sources.Text, string, error) {
	stated := statedEdition(e.Title)
	if len(e.Changes) == 0 && stated == "" {
		return f.loadAct(ctx, e, old, known)
	}
	hash := sha256.New()
	hash.Write([]byte(stated))
	for _, c := range e.Changes {
		hash.Write([]byte(c.Address + "\n"))
	}
	suffix := "+" + hex.EncodeToString(hash.Sum(nil))[:16]
	old.Key, known = strings.TrimSuffix(old.Key, suffix), known && strings.HasSuffix(old.Key, suffix)
	text, source, err := f.loadAct(ctx, e, old, known)
	if text == nil {
		return nil, source, err
	}
	err = f.append(ctx, e, text)
	if text.Key += suffix; err != nil {
		text.Key += "?" // the next run tries again
	}
	return text, source, err
}

const appendedTitle = "Правка от "

func withoutAppended(body string) string {
	main, _, _ := strings.Cut(body, "\n## "+appendedTitle)
	return main
}

// append adds amendments that a text does not contain to its end.
func (f *Folder) append(ctx context.Context, e catalog.Entry, text *sources.Text) error {
	// Set here, because dates of the appended amendments are not in the text.
	date := max(text.Date, statedEdition(e.Title))
	if date == "" {
		date = lastAmendment(text.Document, f.Now().Format(time.DateOnly))
	}
	date = max(date, e.Signed)
	text.Date = date
	body := text.Document.Markdown()
	var problems error
	for _, c := range e.Changes {
		if date > e.Signed && c.Signed <= date || mentions(body, c.Number, c.Signed, c.Signed) {
			continue
		}
		change, err := f.Source.Load(ctx, c.Address, "")
		if err != nil {
			problems = errors.Join(problems, fmt.Errorf("amendment %s: %w", c.Label, err))
			text.Missing = append(text.Missing, c.Label)
			continue
		}
		title := fmt.Sprintf(appendedTitle+"%s № %s", c.Signed[8:]+"."+c.Signed[5:7]+"."+c.Signed[:4], c.Number)
		text.Document.Blocks = append(append(text.Document.Blocks, act.Block{Level: 2, Text: title}), change.Document.Blocks...)
		label := c.Label
		if change.Scanned {
			label += " (распознана со скана)"
		}
		text.Appended = append(text.Appended, label)
		text.Tables = text.Tables || change.Tables
	}
	return problems
}

// loadAct asks the sources of an act for the freshest text.
func (f *Folder) loadAct(ctx context.Context, e catalog.Entry, old Act, known bool) (*sources.Text, string, error) {
	current := known && old.Reader == act.Version
	if current {
		_, err := os.Stat(filepath.Join(f.Dir, filepath.FromSlash(old.Path)))
		current = err == nil
	}
	if len(e.Addresses) == 1 {
		have := ""
		if current && old.Source == e.Addresses[0] {
			have = old.Key
		}
		text, err := f.Source.Load(ctx, e.Addresses[0], have)
		return text, e.Addresses[0], err
	}
	var best *sources.Text
	var from string
	var problems error
	for _, address := range e.Addresses {
		text, err := f.Source.Load(ctx, address, "")
		if err != nil {
			problems = errors.Join(problems, err)
			continue
		}
		if text.Date == "" {
			text.Date = lastAmendment(text.Document, f.Now().Format(time.DateOnly))
		}
		if best == nil || text.Date > best.Date {
			best, from = text, address
		}
	}
	if best == nil {
		return nil, "", problems
	}
	if current && from == old.Source && best.Key == old.Key {
		return nil, from, nil
	}
	return best, from, nil
}

// keep writes a new text and archives the one it replaces.
func (f *Folder) keep(e catalog.Entry, old Act, known bool, text *sources.Text, source, now string, force bool, manifest *Manifest, report *Report) error {
	target := e.Path + extension
	if text == nil {
		if old.Path != target {
			if err := f.move(old.Path, target); err != nil {
				return err
			}
		}
		moved := old.Path != target || old.Topic != e.Topic || old.Label != e.Label || old.Title != e.Title
		old.Path, old.Topic, old.Label, old.Title, old.Level, old.CheckedAt = target, e.Topic, e.Label, e.Title, e.Level, now
		old.Number, old.Signed = e.Number, e.Signed
		manifest.Acts[e.Addresses[0]] = old
		report.Unchanged++
		if moved {
			return f.refreshHeader(old)
		}
		return nil
	}
	body := text.Document.Markdown()
	if utf8.RuneCountInString(strings.TrimSpace(body)) < 100 {
		return fmt.Errorf("%s gave an empty text", source)
	}
	fresh := Act{
		Topic: e.Topic, Label: e.Label, Title: e.Title, Number: e.Number, Signed: e.Signed, Level: e.Level, Path: target, Source: source,
		Key: text.Key, Date: text.Date, Next: text.Next, State: text.State, Missing: text.Missing, Appended: text.Appended, Scanned: text.Scanned, Tables: text.Tables,
		Reader: act.Version, CheckedAt: now,
	}
	today := f.Now().Format(time.DateOnly)
	if fresh.Date > today { // the bank writes the year 3000 when it does not know
		fresh.Date = ""
	}
	if fresh.Date == "" {
		if last := lastAmendment(text.Document, today); last > e.Signed { // older dates belong to other acts
			fresh.Date = last
		}
	}
	if known {
		previous, err := os.ReadFile(f.file(old.Path))
		if err == nil {
			_, before := splitHeader(string(previous))
			// Appended amendments leave when the source puts them into the text.
			is, was := withoutAppended(body), withoutAppended(before)
			if !force && float64(len(is)) < minKept*float64(len(was)) {
				return fmt.Errorf("the new text has %d characters instead of %d, keeping the old one; pass --force if this is right", utf8.RuneCountInString(is), utf8.RuneCountInString(was))
			}
			changed := Update{Path: target, From: old.Date, To: fresh.Date}
			if old.Key != fresh.Key && before != body {
				changed.Archived, err = f.archive(old)
				if err != nil {
					return err
				}
				report.Updated = append(report.Updated, changed)
			} else {
				if err := os.Remove(f.file(old.Path)); err != nil {
					return err
				}
				report.Unchanged++
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	} else {
		report.Added++
	}
	if err := f.write(target, header(fresh)+body); err != nil {
		return err
	}
	manifest.Acts[e.Addresses[0]] = fresh
	return nil
}

// retire drops an act that an official list still names, while the text itself
// says that it is no longer in force. An act with its own line stays and gets a
// warning, because a person has asked for it.
func (f *Folder) retire(e catalog.Entry, old Act, known bool, manifest *Manifest, report *Report) error {
	if !known {
		return nil
	}
	if _, err := f.archive(old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	delete(manifest.Acts, e.Addresses[0])
	report.Removed = append(report.Removed, old.Path)
	return nil
}

// dropUnlisted archives texts whose lines left the list.
func (f *Folder) dropUnlisted(entries []catalog.Entry, manifest *Manifest, report *Report) error {
	listed := map[string]bool{}
	for _, e := range entries {
		listed[e.Addresses[0]] = true
	}
	for address, a := range manifest.Acts {
		if listed[address] {
			continue
		}
		if _, err := f.archive(a); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		delete(manifest.Acts, address)
		report.Removed = append(report.Removed, a.Path)
	}
	return nil
}

// archive moves a text away and returns its new place.
func (f *Folder) archive(a Act) (string, error) {
	base := strings.TrimSuffix(a.Path, extension)
	edition := "редакция " + a.Date
	if a.Date == "" { // the source gave no date, so only the day of the last check is known
		edition = "без даты, проверено " + a.CheckedAt[:len(time.DateOnly)]
	}
	place := filepath.ToSlash(filepath.Join(Archive, fmt.Sprintf("%s (%s)%s", base, edition, extension)))
	for n := 2; ; n++ {
		if _, err := os.Stat(f.file(place)); errors.Is(err, fs.ErrNotExist) {
			return place, f.move(a.Path, place)
		} else if err != nil {
			return "", err
		}
		place = filepath.ToSlash(filepath.Join(Archive, fmt.Sprintf("%s (%s, %d)%s", base, edition, n, extension)))
	}
}

func (f *Folder) move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(f.file(to)), 0o755); err != nil {
		return err
	}
	return os.Rename(f.file(from), f.file(to))
}

func (f *Folder) write(path, content string) error {
	name := f.file(path)
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	// Rename keeps an interrupted write from looking complete.
	partial := name + ".part"
	if err := os.WriteFile(partial, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(partial, name)
}

func (f *Folder) refreshHeader(a Act) error {
	content, err := os.ReadFile(f.file(a.Path))
	if err != nil {
		return err
	}
	_, body := splitHeader(string(content))
	if fresh := header(a) + body; fresh != string(content) {
		return f.write(a.Path, fresh)
	}
	return nil
}

func (f *Folder) file(path string) string { return filepath.Join(f.Dir, filepath.FromSlash(path)) }

func (f *Folder) save(m Manifest) error {
	content, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		return err
	}
	return f.write(manifestFile, string(content)+"\n")
}

func (f *Folder) progress(format string, args ...any) {
	_, _ = fmt.Fprintf(f.Progress, format+"\n", args...)
}

// Load reads the manifest of a folder.
func Load(dir string) (Manifest, error) {
	var m Manifest
	content, err := os.ReadFile(filepath.Join(dir, manifestFile))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(content, &m); err != nil {
		return m, fmt.Errorf("%s: %w", filepath.Join(dir, manifestFile), err)
	}
	return m, nil
}

// Read returns the text of an act from the folder.
func Read(dir string, a Act) (act.Document, error) {
	content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(a.Path)))
	if err != nil {
		return act.Document{}, err
	}
	_, body := splitHeader(string(content))
	return act.ParseMarkdown(body), nil
}
