// Package sources downloads the current text of an act from the official site
// that publishes it.
package sources

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"html"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/paper"
	"github.com/meoyawn/rulaw/internal/pravo"
	"github.com/meoyawn/rulaw/internal/web"
)

// Text is an act as its source gives it now.
type Text struct {
	Key      string // changes together with the text
	Document act.Document
	Date     string   // since when this redaction is in force, YYYY-MM-DD; may be empty
	Next     string   // date of the nearest future redaction, if the source has one
	State    string   // set when the source says that the act is no longer in force
	Missing  []string // amendments the source knows about but has not put into the text
	Appended []string // amendments that stand after the text of the act
	Scanned  bool     // recognized from images, may contain misread characters
	Tables   bool     // has tables restored from the layout of a PDF, cells may be mixed up
}

// Client loads acts.
type Client struct {
	Web    *web.Client
	Portal *pravo.Client
	Now    func() time.Time
}

// Load returns the act at an address, or nil when its key is still have.
func (c *Client) Load(ctx context.Context, address, have string) (*Text, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("address %q: %w", address, err)
	}
	switch {
	case u.Host == "actual.pravo.gov.ru":
		return c.portal(ctx, u, have)
	case strings.HasPrefix(address, publication):
		return c.official(ctx, u, have)
	case strings.HasPrefix(u.Path, "/proxy/ips"):
		return c.bank(ctx, u, have)
	case u.Host == "www.vsrf.ru":
		return c.court(ctx, u, have)
	case u.Fragment != "":
		return c.issue(ctx, u, have)
	}
	return c.file(ctx, u, have)
}

// portal reads actual.pravo.gov.ru: federal acts with a table of contents.
func (c *Client) portal(ctx context.Context, u *url.URL, have string) (*Text, error) {
	fragment, err := url.ParseQuery(u.Fragment)
	if err != nil || fragment.Get("hash") == "" {
		return nil, fmt.Errorf("address %q has no hash", u)
	}
	redaction, err := c.Portal.Current(ctx, fragment.Get("hash"))
	if err != nil {
		return nil, err
	}
	t, err := c.typed(ctx, redaction, have)
	if !errors.Is(err, pravo.ErrNotTyped) || !redaction.Initial { // the published file lacks later amendments
		return t, err
	}
	number, err := c.Portal.Publication(ctx, fragment.Get("hash"))
	if err != nil {
		return nil, err
	}
	t, err = c.Load(ctx, publication+number, have)
	if t != nil {
		t.Date, t.State = redaction.Date, redaction.State
	}
	return t, err
}

// typed reads the portal's own text of a redaction.
func (c *Client) typed(ctx context.Context, redaction pravo.Redaction, have string) (*Text, error) {
	t := &Text{Key: strconv.FormatInt(redaction.ID, 10), Date: redaction.Date, Next: redaction.Next, State: redaction.State}
	if t.Key == have {
		return nil, nil
	}
	text, err := c.Portal.Text(ctx, redaction.ID)
	if err != nil {
		return nil, err
	}
	contents := []byte("{}") // headings are recognized by their wording then
	if redaction.Contents {
		if contents, err = c.Portal.Contents(ctx, redaction.ID); err != nil {
			return nil, err
		}
	}
	t.Document, err = act.ReadPortal(text, contents)
	return t, err
}

var (
	bankOption = regexp.MustCompile(`(?s)<option([^>]*)>([^<]*)`)
	bankText   = regexp.MustCompile(`src="\?(doc_itself=[^"]*)"`)
	dayMonth   = regexp.MustCompile(`(\d{2})\.(\d{2})\.(\d{4})`)
)

const notReady = "(не готова)"

// bank reads pravo.gov.ru/proxy/ips: regional and departmental acts. Its frame
// lists redactions, some of them announced before their text is ready.
func (c *Client) bank(ctx context.Context, u *url.URL, have string) (*Text, error) {
	frame, err := c.windows1251(ctx, u.String())
	if err != nil {
		return nil, err
	}
	inner := bankText.FindStringSubmatch(frame)
	if inner == nil {
		return nil, fmt.Errorf("the bank shows no text at %s", u)
	}
	t := &Text{}
	_, list, _ := strings.Cut(frame, `<select name="doc_editions"`)
	list, _, _ = strings.Cut(list, "</select>")
	selected := false // options after the selected one are not in the text
	for _, option := range bankOption.FindAllStringSubmatch(list, -1) {
		name := strings.Join(strings.Fields(html.UnescapeString(option[2])), " ")
		if selected || strings.Contains(name, notReady) {
			_, name, _ = strings.Cut(name, " - ")
			t.Missing = append(t.Missing, strings.TrimSpace(strings.NewReplacer(notReady, "", "(изм.)", "").Replace(name)))
			continue
		}
		if date := dayMonth.FindStringSubmatch(name); date != nil {
			t.Date = max(t.Date, date[3]+"-"+date[2]+"-"+date[1])
		}
		if strings.Contains(option[1], "selected") {
			t.Key, selected = name, true
		}
	}
	t.Key += "|" + strings.Join(t.Missing, ",")
	if t.Key == have {
		return nil, nil
	}
	address := *u
	address.RawQuery = strings.Replace(html.UnescapeString(inner[1]), "page=1", "page=all", 1)
	page, err := c.windows1251(ctx, address.String())
	if err != nil {
		return nil, err
	}
	_, body, ok := strings.Cut(page, `<div id="text_content"`)
	if !ok {
		return nil, fmt.Errorf("the bank's page of %d bytes at %s has no text block", len(page), address.String())
	}
	if t.Document, err = act.ReadHTML("<div" + body); err != nil {
		return nil, err
	}
	return t, nil
}

var (
	courtFile = regexp.MustCompile(`(?i)(?:href="|")(/media-proxy/upload/[^"?\\]+\.pdf|https://www\.vsrf\.ru/upload/[^"?\\]+\.pdf)`)
	courtText = `<div class="text-text-primary `
)

// court reads a ruling from the page of the Supreme Court: newer ones are
// files, old ones are on the page itself.
func (c *Client) court(ctx context.Context, u *url.URL, have string) (*Text, error) {
	page, err := c.get(ctx, u.String())
	if err != nil {
		return nil, err
	}
	if file := courtFile.FindSubmatch(page); file != nil {
		if string(file[1]) == have {
			return nil, nil
		}
		address, err := u.Parse(string(file[1]))
		if err != nil {
			return nil, err
		}
		t, err := c.file(ctx, address, "")
		if t != nil {
			t.Key = string(file[1])
		}
		return t, err
	}
	_, body, ok := strings.Cut(string(page), courtText)
	if !ok {
		return nil, fmt.Errorf("the court's page %s has neither a file nor a text", u)
	}
	body, _, _ = strings.Cut(body, "<footer")
	body, _, _ = strings.Cut(body, "<script")
	return fromHTML(courtText+body, have)
}

// file reads a document that is a file or a plain page.
func (c *Client) file(ctx context.Context, u *url.URL, have string) (*Text, error) {
	content, err := c.get(ctx, u.String())
	if err != nil {
		return nil, err
	}
	extension := strings.ToLower(path.Ext(u.Path))
	switch {
	case bytes.HasPrefix(content, []byte("%PDF")):
		extension = ".pdf"
	case bytes.HasPrefix(content, []byte(`{\rtf`)):
		extension = ".rtf"
	}
	if extension != ".pdf" && extension != ".rtf" && extension != ".docx" && extension != ".doc" {
		return fromHTML(mainPart(string(content)), have)
	}
	t := &Text{Key: digest(content)}
	if t.Key == have {
		return nil, nil
	}
	dir, err := os.MkdirTemp("", "rulaw-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	name := filepath.Join(dir, "act"+extension)
	if err := os.WriteFile(name, content, 0o600); err != nil {
		return nil, err
	}
	if extension == ".pdf" {
		lines, err := readPaper(ctx, name)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", u, err)
		}
		t.fill(lines)
		return t, nil
	}
	page, err := exec.CommandContext(ctx, "/usr/bin/textutil", "-convert", "html", "-stdout", name).Output()
	if err != nil {
		return nil, fmt.Errorf("convert %s: %w", u, err)
	}
	t.Document, err = act.ReadHTML(string(page))
	return t, err
}

// readPaper does not wait for the recognition of a long scan, which cannot be
// interrupted, once ctx is done.
func readPaper(ctx context.Context, name string) ([]paper.Line, error) {
	type result struct {
		lines []paper.Line
		err   error
	}
	read := make(chan result, 1)
	go func() {
		lines, err := paper.Read(name)
		read <- result{lines, err}
	}()
	select {
	case r := <-read:
		return r.lines, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// fill sets the document from lines of a PDF.
func (t *Text) fill(lines []paper.Line) {
	for _, line := range lines {
		t.Scanned = t.Scanned || line.Scanned
	}
	t.Document = act.Structure(paper.Paragraphs(lines))
	rows := 0 // two cells are often a position and a name under a document
	for _, b := range t.Document.Blocks {
		if b.Row && strings.Count(b.Text, " | ") > 1 {
			rows++
		}
	}
	t.Tables = rows > 2
}

func fromHTML(page, have string) (*Text, error) {
	document, err := act.ReadHTML(page)
	if err != nil {
		return nil, err
	}
	// Menus and counters around the text change daily, so only the text counts.
	t := &Text{Key: digest([]byte(document.Markdown())), Document: document}
	if t.Key == have {
		return nil, nil
	}
	return t, nil
}

// mainPart cuts menus of kzn.ru off.
func mainPart(page string) string {
	for _, marks := range [][2]string{{`<div class="content-body"`, `<footer`}, {`<div class="content-gray"`, `<footer`}, {"<main", "</main>"}, {"<article", "</article>"}} {
		if start := strings.Index(page, marks[0]); start >= 0 {
			body, _, _ := strings.Cut(page[start:], marks[1])
			return body
		}
	}
	return page
}

func digest(content []byte) string { return fmt.Sprintf("%x", sha256.Sum256(content))[:16] }

func (c *Client) windows1251(ctx context.Context, address string) (string, error) {
	content, err := c.get(ctx, address)
	if err != nil {
		return "", err
	}
	decoded, err := charmap.Windows1251.NewDecoder().Bytes(content)
	if err != nil || !utf8.Valid(decoded) {
		return "", errors.Join(fmt.Errorf("decode %s", address), err)
	}
	return string(decoded), nil
}

func (c *Client) get(ctx context.Context, address string) ([]byte, error) {
	return c.Web.Get(ctx, address, nil)
}
