// Command rulaw-build creates and updates the knowledge base that rulaw reads.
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
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/pravo"
)

const usage = `rulaw-build creates and updates the knowledge base for rulaw.

Usage:
  rulaw-build update [--no-vectors] [--force]
  rulaw-build add CODE NAME HASH
  rulaw-build remove CODE

update
  Asks actual.pravo.gov.ru for the redaction in force of every act, loads only
  acts whose redaction changed, and computes vectors only for changed fragments.
  Safe to interrupt and run again. rulaw keeps working meanwhile.
  --no-vectors  load texts and search terms, compute vectors on a later run
  --force       accept a redaction that lost more than 10% of its articles

  Prints JSON: updated acts with added, changed and removed article numbers;
  unchanged; failed (such acts keep their previous text, exit code 1);
  new (codes on http://pravo.gov.ru/codex/ that are not loaded, hash to title)
  and unlisted (loaded acts that left that page); fragments and how many are
  still pending vectors. Progress goes to stderr.

add, remove
  Change the list of acts. HASH is the value after "hash=" in the act's address
  on actual.pravo.gov.ru. Run update afterwards.

Data lives in ~/Library/Application Support/rulaw, or in $RULAW_HOME.
Vectors need the model file in the models directory.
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
	want, known := map[string]int{"update": 0, "add": 3, "remove": 1}[command]
	if !known || len(args) != want {
		return fmt.Errorf("unexpected arguments %q, see rulaw-build --help", append([]string{command}, args...))
	}

	dir, err := home.Dir()
	if err != nil {
		return err
	}
	embedder := embed.New(dir, builder.Model)
	defer embedder.Close()
	b := &builder.Builder{
		Dir: dir,
		Portal: &pravo.Client{
			HTTP: &http.Client{Timeout: 5 * time.Minute}, RetryDelay: 2 * time.Second,
			BaseURL: pravo.DefaultBaseURL, CodesPage: pravo.DefaultCodesPage,
		},
		Embedder: embedder,
		Progress: stderr,
		Now:      time.Now,
	}
	closeAll, err := b.Open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeAll()) }()

	switch command {
	case "add":
		return b.Add(ctx, args[0], args[1], args[2])
	case "remove":
		return b.Remove(ctx, args[0])
	}
	report, err := b.Update(ctx, *force, *skipVectors)
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := errors.Join(err, encoder.Encode(report)); err != nil {
		return err
	}
	if len(report.Failed) > 0 {
		return fmt.Errorf("%d acts failed and keep their previous text", len(report.Failed))
	}
	return nil
}
