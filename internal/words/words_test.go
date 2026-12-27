package words

import (
	"strings"
	"testing"
)

func TestTermsMatchAcrossForms(t *testing.T) {
	for _, c := range []struct {
		text, question string
		match          bool
	}{
		{"наследование по завещанию", "ЗАВЕЩАНИЯ", true},
		{"платёжный отчёт", "отчеты", true},
		{"статьей 158.1 настоящего Кодекса", "158.1", true},
		{"статьей 158¹ настоящего Кодекса", "158.1", true},
		{"статьей 158.1 настоящего Кодекса", "158", false},
		{"купля-продажа", "продажи", true},
	} {
		terms := " " + Index(c.text) + " "
		if got := strings.Contains(terms, " "+Index(c.question)+" "); got != c.match {
			t.Errorf("%q in %q: %v, want %v (terms %q)", c.question, c.text, got, c.match, terms)
		}
	}
}
