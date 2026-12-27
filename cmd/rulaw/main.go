// Command rulaw reads the knowledge base of Russian codes made by rulaw-build.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/reader"
	"github.com/meoyawn/rulaw/internal/search"
	"github.com/meoyawn/rulaw/internal/store"
)

const usage = `rulaw finds articles of Russian codes in a local knowledge base.

Usage:
  rulaw search QUESTION [--words WORDS] [--in CODES] [--limit N] [--mode MODE]
  rulaw get REFERENCE... [--part PART | --outline]
  rulaw toc CODE [HEADING]
  rulaw status

search
  Finds articles by meaning and by words together. Ask in plain Russian:
    rulaw search "сосед залил квартиру, кто платит"
  A question worded closer to the law finds more, so rephrase and search again:
    rulaw search "возмещение вреда имуществу" --words "залив вред собственник" --in ГК,ЖК
  --words  words for the full-text search; by default the question itself.
           All forms of a word match. Words in "quotes" must stand together.
  --in     search only these codes, comma-separated. ГК and НК mean all parts.
  --limit  number of articles, 8 by default.
  --mode   hybrid (default), meaning or words.

  Prints {"results":[{"ref","title","chapter","fragments":[{"parts","text"}],"notes"}]},
  best first. Fragments are excerpts: read the article with get before citing it.
  Repealed articles are never found by search.
  "words_only" appears when the model could not run, with the reason; results
  then come from the full-text search alone.

get
  Prints whole articles by number, exactly:
    rulaw get "ст. 158.1 УК" "ГК 1064" "КоАП 12.9"
  An index is written after a dot: 158.1 is article 158 with superscript 1.
  Some articles are huge (НК above all): --outline lists parts with sizes and
  first words, --part 2 or --part "примечания" prints only one part.
  "repealed": true means the article is no longer in force; notes say since when.

toc
  Lists chapters with their first and last articles. With a HEADING, such as
  "глава 30" or "наследование", lists the articles of matching chapters.

status
  Lists codes with the date of the loaded redaction, the day it was checked
  against the portal, and "next": the date of the nearest known future redaction.

Notes come from the official portal and are not part of the law: rulings of the
Constitutional Court that found a rule unconstitutional, special conditions of
application, changes that take effect later. Check them before relying on a text.
"outdated" lists codes whose next redaction is already in force: the text here
is old until rulaw-build update runs. "url" opens the code on the portal.

Data lives in ~/Library/Application Support/rulaw, or in $RULAW_HOME.
Each search loads the model, computes and exits, no server is left behind. The
very first one after installation may take about 20 seconds.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "rulaw:", err)
		stop()
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, err := io.WriteString(stdout, usage)
		return err
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = io.WriteString(stderr, usage) }
	var keywords, codes, mode, part string
	var limit int
	var outline bool
	switch command {
	case "search":
		flags.StringVar(&keywords, "words", "", "")
		flags.StringVar(&codes, "in", "", "")
		flags.StringVar(&mode, "mode", "hybrid", "")
		flags.IntVar(&limit, "limit", 8, "")
	case "get":
		flags.StringVar(&part, "part", "", "")
		flags.BoolVar(&outline, "outline", false, "")
	case "toc", "status":
	default:
		return fmt.Errorf("unknown command %q, see rulaw --help", command)
	}
	operands, err := parse(flags, args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	dir, err := home.Dir()
	if err != nil {
		return err
	}
	db, err := store.Open(ctx, home.Database(dir))
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	r := reader.Reader{DB: db, Embedder: lazyEmbedder{dir, db}, Today: reader.Today(time.Now())}

	var reply any
	switch command {
	case "search":
		if len(operands) == 0 {
			return errors.New("search needs a question")
		}
		if limit < 1 {
			return fmt.Errorf("--limit %d: want at least 1", limit)
		}
		parsed, err := search.NewModeFromValue(mode)
		if err != nil {
			return err
		}
		reply, err = r.Search(ctx, search.Request{
			Question: strings.Join(operands, " "), Keywords: keywords, Documents: list(codes), Mode: parsed, Limit: limit,
		})
		if err != nil {
			return err
		}
	case "get":
		if len(operands) == 0 {
			return errors.New(`get needs a reference such as "ст. 158.1 УК"`)
		}
		if reply, err = r.Get(ctx, references(operands), part, outline); err != nil {
			return err
		}
	case "toc":
		if len(operands) == 0 {
			return errors.New("toc needs a code, see rulaw status")
		}
		if reply, err = r.Contents(ctx, operands[0], strings.Join(operands[1:], " ")); err != nil {
			return err
		}
	case "status":
		if reply, err = r.Status(ctx); err != nil {
			return err
		}
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(reply)
}

// parse accepts flags before, between and after operands.
func parse(flags *flag.FlagSet, args []string) (operands []string, err error) {
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		if flags.NArg() == 0 {
			return operands, nil
		}
		operands = append(operands, flags.Arg(0))
		args = flags.Args()[1:]
	}
}

// references joins "УК 158.1" given as two shell words into one reference.
func references(operands []string) []string {
	var joined []string
	for _, o := range operands {
		last := len(joined) - 1
		if last >= 0 && !(hasDigit(joined[last]) && hasLetter(joined[last])) {
			joined[last] += " " + o
			continue
		}
		joined = append(joined, o)
	}
	return joined
}

func hasDigit(s string) bool { return strings.ContainsAny(s, "0123456789") }

func hasLetter(s string) bool { return strings.ToLower(s) != strings.ToUpper(s) }

func list(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
}

// lazyEmbedder reads the model's settings only when a search needs them.
type lazyEmbedder struct {
	dir string
	db  *store.DB
}

func (l lazyEmbedder) Question(ctx context.Context, text string) ([]float32, error) {
	model, err := l.db.Model(ctx)
	if err != nil {
		return nil, err
	}
	embedder := embed.New(l.dir, model)
	defer embedder.Close()
	return embedder.Question(ctx, text)
}
