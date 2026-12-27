package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/meoyawn/rulaw/internal/act"
	"github.com/meoyawn/rulaw/internal/home"
	"github.com/meoyawn/rulaw/internal/store"
)

func call(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out, io.Discard)
	return out.String(), err
}

func TestCommands(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RULAW_HOME", dir)
	if _, err := call(t, "status"); err == nil || !strings.Contains(err.Error(), "rulaw-build update") {
		t.Errorf("without a knowledge base: %v, want advice to build it", err)
	}

	db, err := store.Create(t.Context(), home.Database(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AddDocument(t.Context(), "УК", "Уголовный кодекс", "f29a"); err != nil {
		t.Fatal(err)
	}
	documents, err := db.Documents(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	theft := act.Article{Number: "158", Title: "Кража", Path: []string{"Глава 21. Собственность"}, Parts: []act.Part{
		{Label: "часть 1", Paragraphs: []string{"1. Тайное хищение."}}, {Label: "часть 2", Paragraphs: []string{"2. Группой лиц."}},
	}}
	petty := act.Article{Number: "158.1", Title: "Мелкое хищение", Path: theft.Path, Parts: []act.Part{{Paragraphs: []string{"Повторно."}}}}
	repealed := act.Article{Number: "77", Path: []string{"Глава 2. Наказание"}, Repealed: true, Notes: []string{"(Статья утратила силу)"}}
	if _, err := db.Replace(t.Context(), documents[0], store.Loaded{RedactionDate: "2026-12-13"}, "model",
		act.Act{Articles: []act.Article{repealed, theft, petty}}); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		args    []string
		want    []string
		without string
	}{
		{[]string{"get", "УК", "158.1"}, []string{`"ст. 158.1 УК"`, "Повторно.", `"redaction":"2026-12-13"`}, "Тайное"},
		{[]string{"get", "ст. 158 УК", "77 УК"}, []string{"Тайное хищение.", "Группой лиц.", `"repealed":true`, "утратила силу"}, "Повторно"},
		{[]string{"get", "УК 158", "--part", "2"}, []string{`"часть 2 ст. 158 УК"`, "Группой"}, "Тайное"},
		{[]string{"get", "--outline", "УК 158"}, []string{`{"part":"часть 1","chars":18,"begins":"1. Тайное хищение."}`}, `"text"`},
		{[]string{"toc", "УК"}, []string{`{"heading":"Глава 21. Собственность","articles":"158 - 158.1"}`}, "Кража"},
		{[]string{"toc", "ук", "глава", "2"}, []string{"77 (утратила силу)"}, "Кража"},
		{[]string{"toc", "УК", "собственност"}, []string{"158.1. Мелкое хищение"}, "77"},
		{[]string{"search", "хищения", "--mode", "words", "--in", "ук", "--limit", "1"}, []string{"хищение"}, "words_only"},
	} {
		got, err := call(t, c.args...)
		if err != nil {
			t.Errorf("%q: %v", c.args, err)
			continue
		}
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("%q lacks %q: %s", c.args, want, got)
			}
		}
		if strings.Contains(got, c.without) {
			t.Errorf("%q must not contain %q: %s", c.args, c.without, got)
		}
	}
	for _, args := range [][]string{
		{"get", "УК 999"}, {"get", "УК 158", "--part", "9"}, {"get", "ТК 1"}, {"toc", "УК", "глава 3"},
		{"search", "кража", "--in", "ТК"}, {"search", "кража", "--mode", "magic"}, {"search"}, {"unknown"},
	} {
		if got, err := call(t, args...); err == nil {
			t.Errorf("%q: got %s, want an error", args, got)
		}
	}
}
