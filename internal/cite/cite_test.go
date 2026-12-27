package cite

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	codes := []string{"ГК-1", "ГК-2", "УК", "УПК", "КоАП"}
	for text, want := range map[string]Reference{
		"ст. 158.1 УК РФ":            {[]string{"УК"}, "158.1"},
		"УК 158¹":                    {[]string{"УК"}, "158.1"},
		"упк 5":                      {[]string{"УПК"}, "5"},
		"ГК 1064":                    {[]string{"ГК-1", "ГК-2"}, "1064"},
		"гк-2 454":                   {[]string{"ГК-2"}, "454"},
		"454 ГК-2":                   {[]string{"ГК-2"}, "454"},
		"п. 2 ч. 1 ст. 12.21.1 КоАП": {[]string{"КоАП"}, "12.21.1"},
		"часть 3 статьи 14.1.1-1 КоАП РФ": {[]string{"КоАП"}, "14.1.1-1"},
	} {
		if got, err := Parse(text, codes); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Parse(%q) = %+v, %v; want %+v", text, got, err, want)
		}
	}
	for _, text := range []string{"ст. 158", "УК", "ТК 80", ""} {
		if got, err := Parse(text, codes); err == nil {
			t.Errorf("Parse(%q) = %+v, want an error", text, got)
		}
	}
}
