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

## Россия

- **Конституция:** [открыть](` + bank + `1)

### Федеральные законы

**2015**

- **Регистрация недвижимости:** [№ 218-ФЗ от 13.07.2015](` + portal + hash + `) О государственной регистрации недвижимости

## Казань

### Городская Дума

- **Благоустройство:** [Дума № 4-12 от 18.10.2006](https://kzn.ru/a.rtf), копия: [банк](` + bank + `5) Правила благоустройства
  - Правки: [№ 6-12 от 18.12.2026](https://kzn.ru/c.pdf), [№ 2-1 от 01.02.2024](https://kzn.ru/b.pdf)
- *Карта зон:* [страница](https://kzn.ru/map)
- **Советы жильцам:** без ссылки
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.Entry{
		{Topic: "Конституция", Level: catalog.Russia, Addresses: []string{bank + "1"}, Path: "Россия/Конституция"},
		{
			Topic: "Регистрация недвижимости", Label: "№ 218-ФЗ от 13.07.2015", Title: "О государственной регистрации недвижимости",
			Number: "218-ФЗ", Signed: "2015-07-13", Level: catalog.Russia, Addresses: []string{portal + hash},
			Path: "Россия/Федеральные законы/2015-07-13 № 218-ФЗ Регистрация недвижимости",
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
	if !reflect.DeepEqual(got.Acts, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got.Acts, want)
	}
}

func TestParseKeepsActsOfOneIssueApart(t *testing.T) {
	t.Parallel()
	got, err := catalog.Parse(`## Казань

### Городская Дума

- **Опрос жителей:** [Дума № 7-9 от 05.10.2021](https://kzn.ru/issue.pdf#page=122&number=7-9) О порядке
- **Собрания:** [Дума № 6-9 от 05.10.2021](https://kzn.ru/issue.pdf#page=121&number=6-9) О порядке
`)
	if err != nil || len(got.Acts) != 2 {
		t.Errorf("got %d acts, error %v, want 2 acts of one issue", len(got.Acts), err)
	}
}

func TestParseRejects(t *testing.T) {
	t.Parallel()
	for name, list := range map[string]string{
		"two acts in one file": "## Россия\n- **Банки:** [открыть](" + bank + "1)\n- **Банки:** [открыть](" + bank + "2)\n",
		"one act twice":        "## Россия\n- **Банки:** [открыть](" + bank + "1)\n- **Вклады:** [открыть](" + bank + "1)\n",
		"an act of no level":   "## Забор во дворе\n- **Банки:** [открыть](" + bank + "1)\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got, err := catalog.Parse(list); err == nil {
				t.Errorf("got %+v, want an error", got)
			}
		})
	}
}

func TestOfficialListAddsOnlyActsWithoutLines(t *testing.T) {
	t.Parallel()
	hash := func(digit string) string { return portal + strings.Repeat(digit, 64) + "&ttl=1" }
	list, err := catalog.Parse(`## Россия

### Федеральные законы

- **Подряд:** [все действующие](http://actual.pravo.gov.ru/list.html#kinds=107)
- **Искусственный интеллект:** [№ 243-ФЗ от 26.07.2026](` + bank + `7) О поддержке развития технологий
- **Защита потребителей:** [№ 2300-1 от 07.02.1992](` + hash("a") + `) О защите прав потребителей

## Не скачивается

- *Народные заседатели, отменён:* [№ 37-ФЗ от 02.01.2000](` + bank + `8)
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Kinds) != 1 {
		t.Fatalf("kinds: %+v", list.Kinds)
	}
	own := len(list.Acts)
	long := "Об утверждении перечня документов, необходимых для получения государственной услуги, предоставляемой "
	err = list.Expand(list.Kinds[0], []catalog.Listed{
		{Address: hash("a"), Number: "2300-I", Signed: "1992-02-07", Title: "same address, another spelling of the number"},
		{Address: hash("b"), Number: "243-ФЗ", Signed: "2026-07-26", Title: "same act, another source"},
		{Address: hash("c"), Number: "37-ФЗ", Signed: "2000-01-02", Title: "act in italics, another source"},
		{Address: hash("d"), Number: "243-ФЗ", Signed: "2025-07-26", Title: "О другом законе с этим номером"},
		{Address: hash("e"), Number: "5", Signed: "2024-01-10", Title: long + "гражданам"},
		{Address: hash("f"), Number: "5", Signed: "2024-01-10", Title: long + "организациям"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range list.Acts[own:] {
		got = append(got, a.Path)
	}
	want := []string{
		"Россия/Федеральные законы/2025-07-26 № 243-ФЗ О другом законе с этим номером",
		"Россия/Федеральные законы/2024-01-10 № 5 Перечня документов, необходимых для получения государственной услуги…",
		"Россия/Федеральные законы/2024-01-10 № 5 Перечня документов, необходимых для получения государственной услуги… (2)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
