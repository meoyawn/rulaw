package sources_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const portalList = "http://actual.pravo.gov.ru/list.html#kinds=50"

type listedAct struct {
	Hash   string `json:"dochash"`
	Name   string `json:"docnames"`
	Kind   string `json:"docpassing"`
	State  string `json:"docstate"`
	Signed string `json:"docpass0date"`
	Number string `json:"docpass0number"`
}

func portalReply(t *testing.T, promised int, acts []listedAct) string {
	t.Helper()
	reply, err := json.Marshal(map[string]any{"docscount": promised, "docs": acts})
	if err != nil {
		t.Fatal(err)
	}
	return string(reply)
}

// Titles are real. The base keeps rules and leaves out what the state does once.
func TestOfficialListKeepsRules(t *testing.T) {
	t.Parallel()
	const amended, unchanged = "Действует с изменениями", "Действует без изменений"
	cases := []struct {
		signed, state, title string
		keep                 bool
	}{
		{"2022-03-10", amended, "Об особенностях организации и осуществления государственного контроля (надзора), муниципального контроля", true},
		{"1999-09-16", amended, "Вопросы прохождения военной службы", false}, // has its own line in SOURCES.md
		{"2006-08-13", amended, "Об утверждении Правил содержания общего имущества в многоквартирном доме", true},
		{"2024-01-23", unchanged, "О мерах социальной поддержки многодетных семей", true},
		{"2026-09-17", unchanged, "О переносе выходных дней в 2027 году", true},
		{"2022-08-29", unchanged, "О переносе выходных дней в 2022 году", false},
		{"2021-04-30", amended, "ОБ ОРГАНИЗАЦИИ ОТДЫХА ДЕТЕЙ В 2021 ГОДУ", false},
		{"2025-03-19", unchanged, "Об утверждении коэффициента индексации с 1 апреля 2025 г. социальных пенсий", true},
		{"2017-03-16", unchanged, "Об утверждении коэффициента индексации с 1 апреля 2017 г. социальных пенсий", false},
		{"2008-02-04", unchanged, "Об установлении Дня юриста", false},
		{"2011-10-18", unchanged, "Об установлении дипломатических отношений с Тувалу", false},
		{"2025-03-01", unchanged, "О внесении изменений в Правила дорожного движения", false},
		{"2025-03-01", unchanged, "О внеcении изменений в Правила дорожного движения", false}, // Latin "c"
		{"2025-03-01", unchanged, "О награждении государственными наградами Российской Федерации", false},
		{"2025-03-01", "Не вступил в силу", "О правилах, которые ещё не действуют", false},
		{"1995-03-01", unchanged, "Об утверждении Положения о порядке ведения реестра", false},
	}
	var acts []listedAct
	var want []string
	for i, c := range cases {
		acts = append(acts, listedAct{fmt.Sprintf("%064d", i), c.title, "Постановление Правительства Российской Федерации", c.state, strings.ReplaceAll(c.signed, "-", ""), "1"})
		if c.keep {
			want = append(want, c.title)
		}
	}
	listed, err := client(t, map[string]string{"attrsearch": portalReply(t, len(acts), acts)}).Listed(t.Context(), portalList)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range listed {
		got = append(got, a.Title)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func bankReply(t *testing.T, promised int, rows ...string) string {
	t.Helper()
	return windows1251(t, fmt.Sprintf(`<script>top.listSize = %d;</script>`, promised)+strings.Join(rows, ""))
}

func bankRow(nd int, state, name, title string) string {
	return fmt.Sprintf(`<span class="tiny_italic_bold"> %s </span><div class="l_link">
		<a id="link_0" href="?docbody=&link_id=0&nd=%d&intelsearch=" class="bold"> %s </a>
	</div> <span class="bold">%s</span>`, state, nd, name, title)
}

const cabinet = "http://pravo.gov.ru/proxy/ips/?searchres=&bpas=r041600&a6=148000037"

func TestBankListOfARepublic(t *testing.T) {
	t.Parallel()
	const name = "Постановление Кабинета Министров Республики Татарстан от %s № %s"
	page := bankReply(t, 4,
		bankRow(11, "Действует с изменениями", fmt.Sprintf(name, "29.12.2022", "1436"), "Об утверждении Порядка предотвращения причинения животными без владельцев вреда"),
		bankRow(12, "Утратил силу", fmt.Sprintf(name, "30.12.2022", "1437"), "Об утверждении Порядка выдачи удостоверений"),
		bankRow(13, "Действует без изменений", fmt.Sprintf(name, "26.11.2026", "1295"), "Об установлении публичного сервитута в целях размещения газопровода"),
		bankRow(14, "Действует без изменений", "Постановление Верховного Совета от 01.02.1992", "О порядке, у которого нет номера"))
	// The whole list only tells how many acts there are, texts come year by year.
	listed, err := client(t, map[string]string{
		"list_itself=": bankReply(t, 4), "a7type=4&a7from=": "", "a7type=4&a7from=01.01.2022": page,
	}).Listed(t.Context(), cabinet)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Address != "http://pravo.gov.ru/proxy/ips/?docbody=&nd=11" || listed[0].Number != "1436" || listed[0].Signed != "2022-12-29" {
		t.Errorf("got %+v", listed)
	}
}

// Acts that a list lacks go to the archive, so half a list must not pass.
func TestIncompleteOfficialListIsAnError(t *testing.T) {
	t.Parallel()
	act := listedAct{strings.Repeat("a", 64), "О мерах поддержки", "Указ Президента Российской Федерации", "Действует без изменений", "20240123", "63"}
	row := bankRow(11, "Действует без изменений", "Указ Президента Республики Татарстан от 23.01.2024 № 63", "О мерах поддержки")
	for address, pages := range map[string]map[string]string{
		portalList:       {"attrsearch": portalReply(t, 2, []listedAct{act})},
		cabinet:          {"list_itself=": bankReply(t, 2, row)},
		cabinet + "&all": {"list_itself=": bankReply(t, 2), "a7type=4&a7from=": "", "a7type=4&a7from=01.01.2024": bankReply(t, 1, row)},
	} {
		listed, err := client(t, pages).Listed(t.Context(), address)
		if err == nil || !strings.Contains(err.Error(), "promised 2") {
			t.Errorf("%s: got %d acts, error %v", address, len(listed), err)
		}
	}
}
