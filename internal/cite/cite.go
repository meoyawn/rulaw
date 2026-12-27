// Package cite understands references to articles the way people write them:
// "ст. 158.1 УК РФ", "ГК 1064", "п. 2 ст. 12.9 КоАП".
package cite

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Reference points at an article of one or several acts.
type Reference struct {
	Documents []string // ГК without a part means all four of them
	Number    string
}

var (
	marks  = strings.NewReplacer("⁰", ".0", "¹", ".1", "²", ".2", "³", ".3", "⁴", ".4", "⁵", ".5", "⁶", ".6", "⁷", ".7", "⁸", ".8", "⁹", ".9", "^", ".")
	named  = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:ст|статья|статьи|статью|статье)\.?\s*(\d+(?:[.\-]\d+)*)`)
	number = regexp.MustCompile(`(?:^|\s)(\d+(?:[.\-]\d+)*)`)
	word   = regexp.MustCompile(`\pL+(?:-\d+)?`)
)

// Parse reads a reference. Codes are the acts of the knowledge base.
func Parse(text string, codes []string) (Reference, error) {
	clean := strings.TrimSpace(marks.Replace(text))
	var documents []string
	for _, candidate := range word.FindAllString(clean, -1) {
		if documents = Documents(candidate, codes); len(documents) > 0 {
			clean = strings.Replace(clean, candidate, " ", 1) // the 1 in ГК-1 is not an article
			break
		}
	}
	if len(documents) == 0 {
		return Reference{}, fmt.Errorf("reference %q names no loaded act, want one of %s", text, strings.Join(codes, ", "))
	}
	found := named.FindStringSubmatch(clean)
	if found == nil {
		found = number.FindStringSubmatch(clean)
	}
	if found == nil {
		return Reference{}, fmt.Errorf("reference %q has no article number", text)
	}
	return Reference{documents, found[1]}, nil
}

// Documents resolves a code in any letter case. A code without a part number
// covers all parts: ГК means ГК-1, ГК-2, ГК-3 and ГК-4.
func Documents(name string, codes []string) []string {
	name = strings.ToLower(strings.TrimSpace(name))
	if i := slices.IndexFunc(codes, func(c string) bool { return strings.ToLower(c) == name }); i >= 0 {
		return codes[i : i+1 : i+1]
	}
	var parts []string
	for _, c := range codes {
		if family, _, ok := strings.Cut(strings.ToLower(c), "-"); ok && family == name {
			parts = append(parts, c)
		}
	}
	return parts
}
