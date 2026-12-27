package act

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// Markup below repeats what the portal serves, shortened.
const portalText = `<html><head><style>p{}</style></head><body>
<input class="cap" type="checkbox"/><label>Список изменяющих документов</label>
<p class="T" id="p1">РАЗДЕЛ I<br/>ОБЩИЕ ПОЛОЖЕНИЯ</p>
<p class="H" id="p2">Глава 1. Хищения</p>
<p class="H" id="p10">Статья 158. Кража</p>
<p id="p11">1. Кража, предусмотренная статьей 159<span class="W9">3</span> и частью первой<span class="W9">1</span>,&nbsp;-</p>
<p id="p12">наказывается штрафом. <span class="mark">(В редакции Федерального закона <span class="cmd">от 07.12.2011 № 420-ФЗ</span>)</span></p>
<p id="p13">2. <span class="mark">(Часть утратила силу - Федеральный закон <span class="cmd">от 08.12.2003 № 162-ФЗ</span>)</span></p>
<p class="A" id="p9001"><span class="mark">(О несоответствии Конституции Российской Федерации части 1 - Постановление Конституционного Суда Российской Федерации от 08.12.2022 № 53-П)</span></p>
<p class="F" id="p9002"><span class="markx">(Часть 1 с 01.01.2027 в редакции Федерального закона от 30.11.2026 № 363-ФЗ)</span></p>
<p id="p14"><span class="W4">Примечание.</span> Ставка за 1 м<span class="W9">3</span> равна К<span class="W8">т</span>.</p>
<p class="H" id="p20"><span class="ed">Статья 158<span class="W9">1</span>. Мелкое хищение</span></p>
<p id="p21"><span class="ed">Мелкое хищение</span> <span class="edx">наказывается.</span></p>
<p id="p22">Примечание. Мелким считается хищение до 2500 рублей.</p>
<p class="H" id="p30">Глава 2. Сборы</p>
<p class="H" id="p31">Статья 159. </p>
<p class="I" id="p32"><span class="mark">(Статья утратила силу - Федеральный закон от 24.04.2008 № 49-ФЗ)</span></p>
<p class="H" id="p40">Статья 12.21<span class="W9">1-2</span>. Тарифы</p>
<p id="p41">Тарифы:</p>
<table><tbody>
<tr id="r1"><td>Класс</td><td>Подкласс</td><td>Тариф</td></tr>
<tr id="r2"><td rowspan="2"><p class="L">Вредный</p></td><td>3.4</td><td>7 процентов</td></tr>
<tr id="r3"><td>3.3</td><td>6 процентов</td></tr>
</tbody></table>
<p class="Y" id="p50">Президент Российской Федерации    Б.Ельцин</p><p id="p51">Москва, Кремль</p>
</body></html>`

// The portal lists 12.21 before its neighbours, files it outside chapter 2, and
// files the note to 158.1 under the chapter.
const portalContents = `[
{"id":"si","np":"p1","npe":"p51","caption":"РАЗДЕЛ I ОБЩИЕ ПОЛОЖЕНИЯ","unit":"раздел","lvl":0,"state":0},
{"id":"si_a12.21:1-2~","np":"p40","npe":"r3","caption":"Статья 12.21<sup>1-2</sup>. Тарифы","unit":"статья","lvl":1,"state":0},
{"id":"si_h1","np":"p2","npe":"p21","caption":"Глава 1. Хищения","unit":"глава","lvl":1,"state":0},
{"id":"si_h1_a158","np":"p10","npe":"p14","caption":"Статья 158. Кража","unit":"статья","lvl":2,"state":0},
{"id":"si_h1_a158_c1","np":"p11","npe":"p12","caption":"$часть 1","unit":"часть","lvl":3,"state":0},
{"id":"si_h1_a158_c2","np":"p13","npe":"p13","caption":"$часть 2","unit":"часть","lvl":3,"state":1},
{"id":"si_h1_a158_zf1","np":"p14","npe":"p14","caption":"Примечание","unit":"вложение","lvl":3,"state":0},
{"id":"si_h1_a158:1~","np":"p20","npe":"p21","caption":"Статья 158<sup>1</sup>. Мелкое хищение","unit":"статья","lvl":2,"state":0},
{"id":"si_h1_zf7","np":"p22","npe":"p22","caption":"Примечание","unit":"вложение","lvl":2,"state":0},
{"id":"si_h2","np":"p30","npe":"p64688","caption":"Глава 2. Сборы","unit":"глава","lvl":1,"state":0},
{"id":"si_h2_a159","np":"p31","npe":"p32","caption":"Статья 159.","unit":"статья","lvl":2,"state":0}
]`

func parse(t *testing.T, html, contents string) (Act, error) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"redtext": html})
	if err != nil {
		t.Fatal(err)
	}
	document, err := ReadPortal(body, []byte(`{"data":`+contents+`}`))
	if err != nil {
		return Act{}, err
	}
	return ParseMarkdown(document.Markdown()).Act() // the way articles reach the base
}

func TestParsePortalMarkup(t *testing.T) {
	got, err := parse(t, portalText, portalContents)
	if err != nil {
		t.Fatal(err)
	}
	section := "РАЗДЕЛ I ОБЩИЕ ПОЛОЖЕНИЯ"
	want := []Article{
		{
			Number: "158", Title: "Кража", Path: []string{section, "Глава 1. Хищения"},
			Parts: []Part{
				{"часть 1", []string{"1. Кража, предусмотренная статьей 159.3 и частью первой.1, -", "наказывается штрафом."}},
				{"часть 2", []string{"2. (Часть утратила силу - Федеральный закон от 08.12.2003 № 162-ФЗ)"}},
				{"примечание", []string{"Примечание. Ставка за 1 м^3 равна К_т."}},
			},
			Notes: []string{
				"(О несоответствии Конституции Российской Федерации части 1 - Постановление Конституционного Суда Российской Федерации от 08.12.2022 № 53-П)",
				"(Часть 1 с 01.01.2027 в редакции Федерального закона от 30.11.2026 № 363-ФЗ)",
			},
		},
		{
			Number: "158.1", Title: "Мелкое хищение", Path: []string{section, "Глава 1. Хищения"},
			Parts: []Part{
				{"", []string{"Мелкое хищение наказывается."}},
				{"примечание", []string{"Примечание. Мелким считается хищение до 2500 рублей."}},
			},
		},
		{
			Number: "159", Path: []string{section, "Глава 2. Сборы"}, Repealed: true,
			Notes: []string{"(Статья утратила силу - Федеральный закон от 24.04.2008 № 49-ФЗ)"},
		},
		{
			Number: "12.21.1-2", Title: "Тарифы", Path: []string{section, "Глава 2. Сборы"},
			Parts: []Part{{"", []string{
				"Тарифы:", "Класс | Подкласс | Тариф", "Вредный | 3.4 | 7 процентов", "Вредный | 3.3 | 6 процентов",
			}}},
		},
	}
	if len(got.Articles) != len(want) {
		t.Fatalf("got %d articles, want %d", len(got.Articles), len(want))
	}
	for i, a := range got.Articles {
		if len(a.Parts) == 0 {
			a.Parts = nil
		}
		if !reflect.DeepEqual(a, want[i]) {
			t.Errorf("article %d:\n got %+v\nwant %+v", i, a, want[i])
		}
	}
}

func TestParseRejectsContentsThatDoNotFitText(t *testing.T) {
	for name, contents := range map[string]string{
		"unknown paragraph": strings.Replace(portalContents, `"np":"p20"`, `"np":"p777"`, 1),
		"no articles":       `[]`,
	} {
		if got, err := parse(t, portalText, contents); err == nil {
			t.Errorf("%s: got %d articles, want an error", name, len(got.Articles))
		}
	}
}

func TestChunksKeepLongPartsReadable(t *testing.T) {
	item := strings.Repeat("слово ", 60) + "конец;"
	list := []string{"2. Запрещается:"}
	for range 12 {
		list = append(list, item)
	}
	article := Article{Number: "1", Title: "Запреты", Parts: []Part{
		{"часть 1", []string{"1. Коротко."}},
		{"часть 1.1", []string{"1.1. (Утратила силу - Федеральный закон от 01.01.2020 № 1-ФЗ)"}},
		{"часть 2", list},
		{"часть 3", []string{"3. " + strings.Repeat("Одно предложение без абзацев. ", 200)}},
	}}
	chunks := article.Chunks()
	total := 0
	for _, c := range chunks {
		length := utf8.RuneCountInString(c.Text)
		if length > maxChunk+maxLeadIn {
			t.Errorf("fragment of %s has %d characters", c.From, length)
		}
		if c.From == "часть 2" && !strings.HasPrefix(c.Text, "2. Запрещается:") {
			t.Errorf("fragment lost the words that introduce the list: %.60s", c.Text)
		}
		if strings.Contains(c.Text, "Утратила силу") {
			t.Errorf("fragment keeps a repealed part: %.60s", c.Text)
		}
		total += strings.Count(c.Text, "конец;") + strings.Count(c.Text, "Одно предложение")
	}
	if chunks[0].Text != "1. Коротко." || total != 12+200 {
		t.Errorf("fragments lost or repeated text: first %q, %d pieces, want %d", chunks[0].Text, total, 12+200)
	}
	article.Repealed = true
	if got := article.Chunks(); got != nil {
		t.Errorf("repealed article gave %d fragments", len(got))
	}
}
