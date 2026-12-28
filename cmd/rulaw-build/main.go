// Command rulaw-build downloads texts of laws and makes the base that rulaw searches.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/meoyawn/rulaw/internal/builder"
	"github.com/meoyawn/rulaw/internal/catalog"
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/laws"
	"github.com/meoyawn/rulaw/internal/pravo"
	"github.com/meoyawn/rulaw/internal/sources"
	"github.com/meoyawn/rulaw/internal/web"
)

const usage = `rulaw-build keeps the texts of laws and the search base for rulaw up to date.

Usage:
  rulaw-build fetch [--force]
  rulaw-build index [--no-vectors] [--force]
  rulaw-build update [--no-vectors] [--force]
  rulaw-build add CODE NAME HASH
  rulaw-build remove CODE

fetch
  Step 1, network only. Reads the list of acts from SOURCES.md, asks every
  official source for the text in force and writes changed texts to laws/ as
  Markdown. The folder holds only texts in force, git keeps the replaced ones.
  A line "Подряд" in SOURCES.md stands for every lasting act of an official
  list, so new acts appear and repealed ones go on their own. Then compares the
  texts with the official lists of new acts: amendments that a source has not
  applied yet are saved to "Свежие поправки", and the outdated texts get a
  warning in their header. Acts of the last days are published as scans; they
  are recognised on this Mac, about a second a page, and once the source has
  the text, it takes the place of the scan.
  Prints JSON: added, updated, unchanged, removed (deleted acts: they left
  SOURCES.md or an official list, or are no longer in force), failed
  (such acts keep their previous text, exit code 1), outdated (texts with known
  later amendments), new (published acts that SOURCES.md lacks), unlisted
  (codes that left the official page http://pravo.gov.ru/codex/).

index
  Step 2, no network. Loads changed texts of the registered codes from laws/
  into the search base and computes vectors only for changed fragments.
  --no-vectors  load texts and search terms, compute vectors on a later run
  Prints JSON: updated acts with added, changed and removed article numbers;
  unchanged; failed; fragments and how many are still pending vectors.

update
  Both steps. Prints {"texts": …, "search": …}.

  --force  accept a text that became much shorter

add, remove
  Change the list of acts that rulaw searches. HASH is the value after "hash="
  in the act's address on actual.pravo.gov.ru. The act must be in SOURCES.md
  and fetched. Run index afterwards.

All commands are safe to interrupt and run again; rulaw keeps working meanwhile.
Progress goes to stderr. SOURCES.md and laws/ belong to the project folder: the
current directory or the one that holds bin/rulaw-build. The search base lives
in ~/Library/Application Support/rulaw, or in $RULAW_HOME. Vectors need the
model file in the models directory there.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "rulaw-build:", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) (err error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, err := io.WriteString(stdout, usage)
		return err
	}
	command, args := args[0], args[1:]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	skipVectors := flags.Bool("no-vectors", false, "")
	force := flags.Bool("force", false, "")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args = flags.Args()
	want, known := map[string]int{"fetch": 0, "index": 0, "update": 0, "add": 3, "remove": 1}[command]
	if !known || len(args) != want {
		return fmt.Errorf("unexpected arguments %q, see rulaw-build --help", append([]string{command}, args...))
	}

	dir, err := home.Dir()
	if err != nil {
		return err
	}
	project, err := home.Project()
	if err != nil {
		return err
	}
	unlock, err := home.Lock(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, unlock()) }()

	var texts *laws.Report
	if command == "fetch" || command == "update" {
		report, err := fetch(ctx, project, *force, stderr)
		if err != nil {
			return err
		}
		if command == "fetch" {
			return errors.Join(print(stdout, report), failed(len(report.Failed)))
		}
		texts = &report
	}

	embedder := embed.New(dir, builder.Model)
	defer embedder.Close()
	b := &builder.Builder{Dir: dir, Laws: home.Laws(project), Embedder: embedder, Progress: stderr}
	closeBase, err := b.Open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeBase()) }()

	switch command {
	case "add":
		return b.Add(ctx, args[0], args[1], args[2])
	case "remove":
		return b.Remove(ctx, args[0])
	}
	report, err := b.Index(ctx, *force, *skipVectors)
	if texts == nil {
		return errors.Join(err, print(stdout, report), failed(len(report.Failed)))
	}
	return errors.Join(err, print(stdout, map[string]any{"texts": texts, "search": report}), failed(len(texts.Failed)+len(report.Failed)))
}

func fetch(ctx context.Context, project string, force bool, stderr io.Writer) (laws.Report, error) {
	list, err := os.ReadFile(home.Sources(project))
	if err != nil {
		return laws.Report{}, err
	}
	acts, err := catalog.Parse(string(list))
	if err != nil {
		return laws.Report{}, fmt.Errorf("%s: %w", home.Sources(project), err)
	}
	client := &web.Client{HTTP: &http.Client{Timeout: 10 * time.Minute}, RetryDelay: 200 * time.Millisecond}
	source := &sources.Client{
		Web:    client,
		Portal: &pravo.Client{Web: client, BaseURL: pravo.DefaultBaseURL, CodesPage: pravo.DefaultCodesPage},
		Now:    time.Now,
	}
	listed, err := officialLists(ctx, source, acts.Kinds, stderr)
	if err != nil { // acts of a list that is not known must not be deleted
		return laws.Report{}, fmt.Errorf("%w, nothing is changed", err)
	}
	for i, kind := range acts.Kinds {
		if err := acts.Expand(kind, listed[i]); err != nil {
			return laws.Report{}, err
		}
	}
	folder := &laws.Folder{Dir: home.Laws(project), Source: source, Lists: laws.Lists, Progress: stderr, Now: time.Now}
	return folder.Fetch(ctx, acts.Acts, force)
}

// officialLists reads the lists of different sites at once and those of one
// site in turn: each of them takes the site minutes.
func officialLists(ctx context.Context, source *sources.Client, kinds []catalog.Kind, stderr io.Writer) ([][]catalog.Listed, error) {
	bySite := map[string][]int{}
	for i, kind := range kinds {
		u, err := url.Parse(kind.Address)
		if err != nil {
			return nil, fmt.Errorf("address of %s: %w", kind.Folder, err)
		}
		bySite[u.Host] = append(bySite[u.Host], i)
	}
	lists := make([][]catalog.Listed, len(kinds))
	var progress sync.Mutex
	sites, ctx := errgroup.WithContext(ctx)
	for _, site := range bySite {
		sites.Go(func() error {
			for _, i := range site {
				listed, err := source.Listed(ctx, kinds[i].Address)
				if err != nil {
					return fmt.Errorf("%s: %w", kinds[i].Folder, err)
				}
				lists[i] = listed
				progress.Lock()
				_, _ = fmt.Fprintf(stderr, "%s: %d acts in the official list\n", kinds[i].Folder, len(listed))
				progress.Unlock()
			}
			return nil
		})
	}
	return lists, sites.Wait()
}

func print(stdout io.Writer, report any) error {
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(report)
}

func failed(acts int) error {
	if acts == 0 {
		return nil
	}
	return fmt.Errorf("%d acts failed and keep their previous text", acts)
}
