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
	"os"
	"os/signal"
	"syscall"
	"time"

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
  Markdown. The replaced redaction moves to laws/Архив. Then compares regional
  texts with the official lists of new acts: amendments that a source has not
  applied yet are saved to "Свежие поправки", and the outdated texts get a
  warning in their header.
  Prints JSON: added, updated (with the place of the previous redaction),
  unchanged, removed (acts that left SOURCES.md, moved to the archive), failed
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
	entries, err := catalog.Parse(string(list))
	if err != nil {
		return laws.Report{}, fmt.Errorf("%s: %w", home.Sources(project), err)
	}
	client := &web.Client{HTTP: &http.Client{Timeout: 10 * time.Minute}, RetryDelay: 200 * time.Millisecond}
	folder := &laws.Folder{
		Dir: home.Laws(project),
		Source: &sources.Client{
			Web:    client,
			Portal: &pravo.Client{Web: client, BaseURL: pravo.DefaultBaseURL, CodesPage: pravo.DefaultCodesPage},
		},
		Lists: laws.Lists, Progress: stderr, Now: time.Now,
	}
	return folder.Fetch(ctx, entries, force)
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
