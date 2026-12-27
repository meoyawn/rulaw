package laws

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/meoyawn/rulaw/internal/act"
)

const headerMark = "---\n"

// header tells people and assistants what the file is and how fresh it is.
func header(a Act) string {
	var out strings.Builder
	line := func(name, value string) {
		if value != "" {
			fmt.Fprintf(&out, "%s: %s\n", name, value)
		}
	}
	out.WriteString(headerMark)
	line("о чём", a.Topic)
	line("акт", a.Label)
	line("название", a.Title)
	line("уровень", a.Level)
	line("редакция", a.Date)
	line("следующая редакция", a.Next)
	line("источник", a.Source)
	for _, warning := range warnings(a) {
		line("внимание", warning)
	}
	out.WriteString(headerMark + "\n")
	return out.String()
}

func warnings(a Act) []string {
	var all []string
	if a.State != "" {
		all = append(all, "источник отмечает, что акт больше не действует: "+a.State)
	}
	if len(a.Missing) > 0 {
		all = append(all, "источник ещё не внёс в текст правки: "+strings.Join(a.Missing, "; "))
	}
	if len(a.Appended) > 0 {
		all = append(all, "этих правок в самом тексте нет, они стоят в конце файла, применяйте их по порядку: "+strings.Join(a.Appended, "; "))
	}
	for _, file := range a.Amendment {
		all = append(all, "есть более поздний акт, которого нет в этом тексте: "+file)
	}
	if a.Scanned {
		all = append(all, "текст распознан со скана, цифры и имена сверяйте с источником")
	}
	if a.Tables {
		all = append(all, "таблицы восстановлены из PDF, ячейки могли перемешаться, цифры из таблиц сверяйте с источником")
	}
	return all
}

func splitHeader(content string) (head, body string) {
	rest, ok := strings.CutPrefix(content, headerMark)
	if !ok {
		return "", content
	}
	head, body, ok = strings.Cut(rest, "\n"+headerMark+"\n")
	if !ok {
		return "", content
	}
	return head, body
}

var (
	months = map[string]string{
		"января": "01", "февраля": "02", "марта": "03", "апреля": "04", "мая": "05", "июня": "06",
		"июля": "07", "августа": "08", "сентября": "09", "октября": "10", "ноября": "11", "декабря": "12",
	}
	writtenDate = regexp.MustCompile(`(\d{1,2})\s+(января|февраля|марта|апреля|мая|июня|июля|августа|сентября|октября|ноября|декабря)\s+(\d{4})`)
	shortDate   = regexp.MustCompile(`(\d{2})\.(\d{2})\.(\d{4})`)
	amendedBy   = regexp.MustCompile(`(?i)(?:в редакции|в ред\.|с изменениями|изм\. от|с изм\.)`)
)

const headBlocks = 40 // amendments are listed at the top of a text

// lastAmendment finds the latest date in the list of amendments at the top.
// Dates after today belong to rules that are not in force yet.
func lastAmendment(d act.Document, today string) string {
	last := ""
	head := d.Blocks[:min(headBlocks, len(d.Blocks))]
	for i, b := range head {
		text := b.Text + " " + strings.Join(b.Notes, " ")
		if !amendedBy.MatchString(text) {
			continue
		}
		// "С изменениями и дополнениями от:" stands above its dates.
		if i+1 < len(head) && strings.HasSuffix(strings.TrimSpace(b.Text), ":") {
			text += " " + head[i+1].Text
		}
		for _, date := range dates(text) {
			if date <= today {
				last = max(last, date)
			}
		}
	}
	return last
}

// statedEdition reads the date that the list of sources gives for a text with
// amendments applied: the city publishes such texts without a date.
func statedEdition(title string) string {
	_, date, _ := strings.Cut(title, "с правками от ")
	return latestDate(date)
}

func latestDate(text string) string { return slices.Max(append(dates(text), "")) }

func dates(text string) (all []string) {
	for _, m := range writtenDate.FindAllStringSubmatch(text, -1) {
		all = append(all, fmt.Sprintf("%s-%s-%02s", m[3], months[m[2]], m[1]))
	}
	for _, m := range shortDate.FindAllStringSubmatch(text, -1) {
		all = append(all, m[3]+"-"+m[2]+"-"+m[1])
	}
	return all
}

// writeContents lists the folder for people.
func (f *Folder) writeContents(m Manifest) error {
	acts := make([]Act, 0, len(m.Acts))
	for _, a := range m.Acts {
		acts = append(acts, a)
	}
	rank := map[string]int{"Россия": 0, "Татарстан": 1, "Казань": 2}
	slices.SortFunc(acts, func(a, b Act) int {
		return cmp.Or(cmp.Compare(rank[a.Level], rank[b.Level]), cmp.Compare(path.Dir(a.Path), path.Dir(b.Path)), cmp.Compare(a.Path, b.Path))
	})
	var out strings.Builder
	fmt.Fprintf(&out, "# Тексты законов\n\nПроверено по источникам: %s. Всего актов: %d. Файл создаёт `rulaw-build fetch`, правки в нём пропадут.\n", m.CheckedAt[:10], len(acts))
	folder := ""
	for _, a := range acts {
		if dir := path.Dir(a.Path); dir != folder {
			folder = dir
			fmt.Fprintf(&out, "\n## %s\n\n", strings.ReplaceAll(folder, "/", ": "))
		}
		name := strings.TrimSuffix(path.Base(a.Path), extension)
		fmt.Fprintf(&out, "- [%s](<%s>)", name, a.Path)
		if a.Date != "" {
			fmt.Fprintf(&out, ", редакция %s", a.Date)
		}
		for _, warning := range warnings(a) {
			fmt.Fprintf(&out, ". **Внимание:** %s", warning)
		}
		out.WriteString("\n")
	}
	return f.write(contentsFile, out.String())
}
