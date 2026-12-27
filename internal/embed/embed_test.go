package embed_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/meoyawn/rulaw/internal/builder"
	"github.com/meoyawn/rulaw/internal/embed"
	"github.com/meoyawn/rulaw/internal/home"
)

func cosine(a, b []float32) (dot float64) {
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
	}
	return dot
}

// Runs the real model, so it needs the 3 GB file and takes a few seconds.
func TestEmbedder(t *testing.T) {
	dir, err := home.Dir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "models", builder.Model.File)); err != nil {
		t.Skip("no model: ", err)
	}
	e := embed.New(dir, builder.Model)
	defer e.Close()

	// More texts than fit in one run, of very different length.
	passages := []string{
		"Вред, причиненный имуществу гражданина, подлежит возмещению в полном объеме лицом, причинившим вред.",
		"Ежегодный основной оплачиваемый отпуск предоставляется работникам продолжительностью 28 календарных дней.",
		"Кража, то есть тайное хищение чужого имущества, наказывается штрафом.",
	}
	texts := append([]string{}, passages...)
	for i := range 20 {
		texts = append(texts, strings.Repeat("Лесной участок предоставляется в аренду. ", 1+i%7*4))
	}
	together, err := e.Documents(t.Context(), texts)
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range texts {
		if i >= len(passages) && i%6 != 0 {
			continue
		}
		alone, err := e.Documents(t.Context(), []string{text})
		if err != nil {
			t.Fatal(err)
		}
		if c := cosine(alone[0], together[i]); c < 0.999 || c > 1.001 {
			t.Errorf("text %d: cosine %f between its vectors made alone and among others", i, c)
		}
	}

	for want, question := range []string{"сосед залил квартиру, кто платит?", "сколько дней отдыха положено в год?", "украли велосипед"} {
		vector, err := e.Question(t.Context(), question)
		if err != nil {
			t.Fatal(err)
		}
		best := 0
		for i := range together {
			if cosine(vector, together[i]) > cosine(vector, together[best]) {
				best = i
			}
		}
		if best != want {
			t.Errorf("%q is closest to %q", question, texts[best])
		}
	}

	if _, err := e.Documents(t.Context(), []string{strings.Repeat("закон ", 3000)}); err == nil || !strings.Contains(err.Error(), "does not fit") {
		t.Errorf("a text longer than the model takes: %v", err)
	}
}
