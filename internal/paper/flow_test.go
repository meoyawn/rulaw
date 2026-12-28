package paper

import (
	"reflect"
	"testing"

	"github.com/meoyawn/rulaw/internal/act"
)

func line(page int, x, y, width float64, text string) Line {
	return Line{Page: page, X: x, Y: y, Width: width, Height: 0.015, Text: text}
}

func TestParagraphs(t *testing.T) {
	t.Parallel()
	got := Paragraphs([]Line{
		line(0, 0.45, 0.10, 0.10, "ЗАКОН"),
		line(0, 0.30, 0.15, 0.40, "О тишине в Респуб-"),
		line(0, 0.35, 0.17, 0.30, "лике Татарстан"),
		line(0, 0.14, 0.30, 0.80, "Внести в Закон Nº 131-3РТ изменение: опера-"),
		line(0, 0.08, 0.32, 0.86, "тивно-розыскная работа по-прежнему ведётся по всей"),
		line(0, 0.08, 0.34, 0.20, "республике;"),
		line(0, 0.14, 0.36, 0.80, "пункт 2 признать утратившим силу и далее по-"),
		line(0, 0.50, 0.96, 0.02, "1"),
		line(1, 0.08, 0.05, 0.86, "прежнему применять статью 5 настоящего закона во всех"),
		line(1, 0.08, 0.07, 0.10, "случаях."),
		line(1, 0.08, 0.20, 0.20, "Мэр города"),
		line(1, 0.78, 0.201, 0.14, "И.Р.Метшин"),
	})
	want := []act.Paragraph{
		{Text: "ЗАКОН", Centered: true},
		{Text: "О тишине в Республике Татарстан", Centered: true},
		{Text: "Внести в Закон № 131-ЗРТ изменение: оперативно-розыскная работа по-прежнему ведётся по всей республике;"},
		{Text: "пункт 2 признать утратившим силу и далее по-прежнему применять статью 5 настоящего закона во всех случаях."},
		{Text: "Мэр города | И.Р.Метшин", Row: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestGarbledTextLayer(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"рЕшЕ,ниЕ клзлнскоЙ ГОРОДСКОЙ дуI\\4ы о внесении изменений":                true,
		"РЕШЕНИЕ Казанской городской Думы о внесении изменений, формат PDF и IPv6": false,
	} {
		if got := Garbled([]Line{line(0, 0, 0, 1, text)}); got != want {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
}

func TestDigitInLawNumbersOfScans(t *testing.T) {
	t.Parallel()
	lines, err := parse("0\t0\t0\t1\t0.01\tscan\tзаконы № 150-Ф3, № 6-ФК3 и № 35-ФЗ, ст. 3\n0\t0\t0\t1\t0.01\ttext\t№ 150-Ф3\n")
	if err != nil {
		t.Fatal(err)
	}
	if scan, text := lines[0].Text, lines[1].Text; scan != "законы № 150-ФЗ, № 6-ФКЗ и № 35-ФЗ, ст. 3" || text != "№ 150-Ф3" {
		t.Errorf("scan %q, text %q", scan, text)
	}
}
