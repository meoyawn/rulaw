package catalog_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/meoyawn/rulaw/internal/catalog"
)

const (
	portal = "http://actual.pravo.gov.ru/content/content.html#hash="
	bank   = "http://pravo.gov.ru/proxy/ips/?docbody=&nd="
)

func TestParse(t *testing.T) {
	t.Parallel()
	hash := strings.Repeat("ab", 32)
	got, err := catalog.Parse(`| [Банк](http://pravo.gov.ru) | не документ |

### Забор

**Россия**

- **Регистрация:** [218-ФЗ от 13.07.2015](` + portal + hash + `&ttl=1) О государственной регистрации
- **Управляющие компании:** [Постановление Правительства № 416 от 15.05.2013](` + portal + strings.Repeat("cd", 32) + `&ttl=1) О порядке

**Казань**

- **Благоустройство:** [Дума № 4-12 от 18.10.2006](https://kzn.ru/a.rtf), копия: [банк](` + bank + `5) Правила благоустройства
  - Правки: [№ 6-12 от 18.12.2026](https://kzn.ru/c.pdf), [№ 2-1 от 01.02.2024](https://kzn.ru/b.pdf)
- *Карта зон:* [страница](https://kzn.ru/map)
- **Советы жильцам:** без ссылки

## Приложение В. Федеральные законы

**2015**

- **Регистрация недвижимости:** [№ 218-ФЗ от 13.07](` + portal + hash + `) О государственной регистрации недвижимости
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.Entry{
		{
			Topic: "Регистрация недвижимости", Label: "№ 218-ФЗ от 13.07.2015", Title: "О государственной регистрации недвижимости",
			Number: "218-ФЗ", Signed: "2015-07-13", Level: catalog.Russia, Addresses: []string{portal + hash},
			Path: "Россия/Федеральные законы/2015-07-13 № 218-ФЗ Регистрация недвижимости",
		},
		{
			Topic: "Управляющие компании", Label: "Постановление Правительства № 416 от 15.05.2013", Title: "О порядке",
			Number: "416", Signed: "2013-05-15", Level: catalog.Russia, Addresses: []string{portal + strings.Repeat("cd", 32) + "&ttl=1"},
			Path: "Россия/Постановления Правительства/2013-05-15 № 416 Управляющие компании",
		},
		{
			Topic: "Благоустройство", Label: "Дума № 4-12 от 18.10.2006", Title: "копия:  Правила благоустройства",
			Number: "4-12", Signed: "2006-10-18", Level: catalog.Kazan, Addresses: []string{"https://kzn.ru/a.rtf", bank + "5"},
			Changes: []catalog.Change{
				{Label: "№ 2-1 от 01.02.2024", Number: "2-1", Signed: "2024-02-01", Address: "https://kzn.ru/b.pdf"},
				{Label: "№ 6-12 от 18.12.2026", Number: "6-12", Signed: "2026-12-18", Address: "https://kzn.ru/c.pdf"},
			},
			Path: "Казань/Городская Дума/2006-10-18 № 4-12 Благоустройство",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestParseKeepsActsOfOneIssueApart(t *testing.T) {
	t.Parallel()
	got, err := catalog.Parse(`## Приложение Ж. Казань, решения

- **Опрос жителей:** [Дума № 7-9 от 05.10.2021](https://kzn.ru/issue.pdf#page=122&number=7-9) О порядке
- **Собрания:** [Дума № 6-9 от 05.10.2021](https://kzn.ru/issue.pdf#page=121&number=6-9) О порядке
`)
	if err != nil || len(got) != 2 {
		t.Errorf("got %d acts, error %v, want 2 acts of one issue", len(got), err)
	}
}

func TestParseRejectsTwoActsInOneFile(t *testing.T) {
	t.Parallel()
	list := "**Россия**\n- **Банки:** [открыть](" + bank + "1)\n- **Банки:** [открыть](" + bank + "2)\n"
	if got, err := catalog.Parse(list); err == nil {
		t.Errorf("got %+v, want an error", got)
	}
}
