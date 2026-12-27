// Package words turns Russian legal text into search terms. The builder and
// the reader must agree on it, so changing its output requires a new
// store.Schema.
package words

import (
	"regexp"
	"strings"

	"github.com/kljensen/snowball/russian"
)

// A number keeps its index, so 158.1 never matches 158 or 1.
var token = regexp.MustCompile(`\d+(?:[.\-]\d+)*|\pL+`)

var superscripts = strings.NewReplacer(
	"⁰", ".0", "¹", ".1", "²", ".2", "³", ".3", "⁴", ".4",
	"⁵", ".5", "⁶", ".6", "⁷", ".7", "⁸", ".8", "⁹", ".9", "ё", "е",
)

// Terms returns stemmed terms in text order.
func Terms(text string) []string {
	found := token.FindAllString(superscripts.Replace(strings.ToLower(text)), -1)
	for i, t := range found {
		found[i] = russian.Stem(t, true)
	}
	return found
}

// Index renders text for the full-text table.
func Index(text string) string { return strings.Join(Terms(text), " ") }

// Query renders a question as a full-text expression. Words in quotes must
// stand next to each other; any other word is optional and only adds weight.
func Query(question string) string {
	var clauses []string
	for i, piece := range strings.Split(question, `"`) {
		terms := Terms(piece)
		if i%2 == 1 && len(terms) > 1 {
			clauses = append(clauses, `"`+strings.Join(terms, " ")+`"`)
			continue
		}
		for _, t := range terms {
			if !stop[t] {
				clauses = append(clauses, `"`+t+`"`)
			}
		}
	}
	return strings.Join(clauses, " OR ")
}

// stop holds stems that carry no legal meaning in a question.
var stop = func() map[string]bool {
	set := map[string]bool{}
	for _, t := range Terms(`и в во не что он на я с со как а то все она так его но да ты к у же вы за бы по
		только ее мне было вот от меня еще нет о из ему теперь когда даже ну ли если уже или ни быть был него до
		вас опять уж вам ведь там потом себя ничего ей может они тут где есть надо ней для мы тебя их чем была сам
		чтоб без будто чего раз тоже себе под будет ж тогда кто этот того потому этого какой ним здесь этом один мой
		тем чтобы нее сейчас были куда зачем при об это можно ли нужно мной моя мои мою моего какие какая какое каких
		сколько могут может могу должен должна должны нельзя кому кого чей почему`) {
		set[t] = true
	}
	return set
}()
