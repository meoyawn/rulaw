package sources

import (
	"strings"
	"testing"

	"github.com/meoyawn/rulaw/internal/paper"
)

func TestActIsCutOutOfAnIssue(t *testing.T) {
	t.Parallel()
	pages := []string{
		// The contents name the same acts and end on the page where the first one starts.
		`Решение Казанской городской Думы от 05.10.2021 №5-9
О внесении изменений 3`,
		`2
Сборник документов и правовых актов муниципального образования г. Казани
Решение Казанской городской Думы
от 05.10.2021 №4-9
Об инициативных проектах`,
		`Мэр города И.Р.Метшин
Решение Казанской городской Думы
от 05.10.2021 №5-9
О внесении изменений в решение
Казанской городской Думы
от 17.02.2006 №2-6
«О порядке организации»
Постановление Исполнительного комитета г.Казани
от 12.02.2019 №515 «Об услугах» не меняется.
Спецвыпуск Спецвыпуск от 14 октября 2021 г.
Спецвыпуск
14 октября 2021 г.`,
		"№\u00a039 (621) 14\u00a0октября 2021 г.\n" + `Приложение к решению
Казанской городской Думы
от 05.10.2021 №5-9
Постановление Руководителя
Исполнительного комитета г.Казани
от 06.10.2021 №7154р
О другом`,
	}
	var lines []paper.Line
	for i, page := range pages {
		for _, text := range strings.Split(page, "\n") {
			lines = append(lines, paper.Line{Page: i, Text: text})
		}
	}
	for _, c := range []struct {
		page               int
		number, start, end string // end is empty when an error is expected
	}{
		{2, "4-9", "Решение Казанской городской Думы", "Мэр города И.Р.Метшин"},
		{3, "5-9", "Решение Казанской городской Думы", "от 05.10.2021 №5-9"},
		{4, "7154р", "Постановление Руководителя", "О другом"},
		{4, "5-9", "", ""}, // only its appendix is there
		{3, "9-5", "", ""},
	} {
		got, err := oneAct(lines, c.page, c.number)
		if c.end == "" {
			if err == nil {
				t.Errorf("№ %s on page %d: got %d lines, want an error", c.number, c.page, len(got))
			}
			continue
		}
		if err != nil {
			t.Errorf("№ %s on page %d: %v", c.number, c.page, err)
			continue
		}
		if first, last := got[0].Text, got[len(got)-1].Text; first != c.start || last != c.end {
			t.Errorf("№ %s: got from %q to %q, want from %q to %q", c.number, first, last, c.start, c.end)
		}
		for _, line := range got {
			if strings.Contains(line.Text, "14 октября") || strings.Contains(line.Text, "Сборник") {
				t.Errorf("№ %s has a running title %q", c.number, line.Text)
			}
		}
	}
}
