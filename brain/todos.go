package brain

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
)

type Todo struct {
	Text        string `json:"text"`
	Due         string `json:"due"`
	DueLabel    string `json:"dueLabel"`
	Est         string `json:"est"`
	EstLabel    string `json:"estLabel"`
	Goal        string `json:"goal"`
	Folder      string `json:"folder"`
	FolderTitle string `json:"folderTitle"`
	File        string `json:"file"`
	// ID (`<file>#<line index>`) and Hash name the line a write is about.
	ID      string   `json:"id"`
	Hash    string   `json:"hash"`
	Plan    string   `json:"plan"`
	Doing   bool     `json:"doing"`
	Repeat  string   `json:"repeat"`
	Planned string   `json:"planned"`
	Prio    string   `json:"prio"`
	Goals   []string `json:"goals"`
	Meta    bool     `json:"meta"`
}

var (
	todoRe  = regexp.MustCompile(`^- \[ \] (.*)$`)
	fieldRe = regexp.MustCompile(`\[([a-z]+)::\s*([^\]]*)\]`)
)

// ParseTodo reads one Roadmap line as an open todo. Ticked lines, routines (`every::`) and indented subtasks are not todos.
func ParseTodo(line string) (Todo, bool) {
	m := todoRe.FindStringSubmatch(strings.TrimRight(line, " \r"))
	if m == nil {
		return Todo{}, false
	}
	fields := map[string]string{}
	for _, f := range fieldRe.FindAllStringSubmatch(m[1], -1) {
		fields[f[1]] = strings.TrimSpace(f[2])
	}
	if _, routine := fields["every"]; routine {
		return Todo{}, false
	}
	text := strings.Join(strings.Fields(fieldRe.ReplaceAllString(m[1], "")), " ")
	return Todo{Text: text, Due: fields["due"], Est: fields["est"], Goal: fields["goal"]}, true
}

// Todos are the open todos of every visible area and project's Roadmap.md.
func (b *Brain) Todos() ([]Todo, error) {
	var todos []Todo
	err := b.walkFolders(func(rel string) error {
		file := filepath.Join(b.Root, rel, "Roadmap.md")
		f, err := os.Open(file)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		defer f.Close()

		folder, err := b.folder(rel)
		if err != nil {
			return err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for i := 0; sc.Scan(); i++ {
			raw := sc.Text()
			if t, ok := ParseTodo(raw); ok {
				t.Folder, t.FolderTitle, t.File = rel, folder.Title, rel+"/Roadmap.md"
				t.EstLabel = EstimateLabel(t.Est)
				t.ID, t.Hash = fmt.Sprintf("%s#%d", t.File, i), HashLine(raw)
				if l, ok := ParseLine(raw); ok {
					t.Plan, t.Doing, t.Repeat = l.Plan, l.Doing, l.Repeat
					t.Planned, t.Prio, t.Goals, t.Meta = l.Planned, l.Prio, l.Goals, l.Meta
				}
				todos = append(todos, t)
			}
		}
		return sc.Err()
	})
	return todos, err
}

type Agenda struct {
	Overdue  []Todo `json:"overdue"`
	Today    []Todo `json:"today"`
	Upcoming []Todo `json:"upcoming"`
	Undated  int    `json:"undated"`
}

// Plan puts dated todos in three groups, each sorted by the start of its due period then text: overdue once the
// period has ended, today when due that very day, upcoming otherwise (a month still running is upcoming).
func Plan(todos []Todo, today date.Date) Agenda {
	var a Agenda
	type dated struct {
		todo  Todo
		start date.Date
	}
	var all []dated
	for _, t := range todos {
		start, _, ok := Period(t.Due)
		if !ok {
			a.Undated++
			continue
		}
		t.DueLabel = DueLabel(t.Due, today)
		all = append(all, dated{t, start})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].start != all[j].start {
			return all[i].start.Before(all[j].start)
		}
		return all[i].todo.Text < all[j].todo.Text
	})

	for _, d := range all {
		_, end, _ := Period(d.todo.Due)
		switch {
		case end.Before(today):
			a.Overdue = append(a.Overdue, d.todo)
		case d.todo.Due == today.String():
			a.Today = append(a.Today, d.todo)
		default:
			a.Upcoming = append(a.Upcoming, d.todo)
		}
	}
	return a
}

var dueRe = regexp.MustCompile(`^(\d{4})(?:-(\d{2})(?:-(\d{2}))?|-Q([1-4]))?$`)

// Period is the first and last day of a due: a day, a month (2026-12), a quarter (2027-Q1) or a year.
func Period(due string) (date.Date, date.Date, bool) {
	m := dueRe.FindStringSubmatch(due)
	if m == nil {
		return date.Date{}, date.Date{}, false
	}
	y, _ := strconv.Atoi(m[1])
	switch {
	case m[3] != "":
		d, err := date.Parse(due)
		return d, d, err == nil
	case m[2] != "":
		mo, _ := strconv.Atoi(m[2])
		if mo < 1 || mo > 12 {
			return date.Date{}, date.Date{}, false
		}
		start := date.Date{Year: y, Month: time.Month(mo), Day: 1}
		return start, start.AddMonths(1).AddDays(-1), true
	case m[4] != "":
		q, _ := strconv.Atoi(m[4])
		start := date.Date{Year: y, Month: time.Month((q-1)*3 + 1), Day: 1}
		return start, start.AddMonths(3).AddDays(-1), true
	default:
		return date.Date{Year: y, Month: 1, Day: 1}, date.Date{Year: y, Month: 12, Day: 31}, true
	}
}

var months = []string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."}

// DueLabel says a due in plain French: « 7 déc. », « 15 janv. 2027 », « nov. 2026 », « T1 2027 ».
func DueLabel(due string, today date.Date) string {
	m := dueRe.FindStringSubmatch(due)
	start, _, ok := Period(due)
	if m == nil || !ok {
		return due
	}
	switch {
	case m[3] != "":
		label := fmt.Sprintf("%d %s", start.Day, months[start.Month-1])
		if start.Year != today.Year {
			label += fmt.Sprintf(" %d", start.Year)
		}
		return label
	case m[2] != "":
		return fmt.Sprintf("%s %d", months[start.Month-1], start.Year)
	case m[4] != "":
		return fmt.Sprintf("T%s %d", m[4], start.Year)
	default:
		return m[1]
	}
}

var estRe = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m?)?$`)

// EstimateLabel says an estimate for people: 30m → « 30 min », 2h → « 2 h », 1h30m → « 1 h 30 ».
func EstimateLabel(est string) string {
	m := estRe.FindStringSubmatch(strings.TrimSpace(est))
	if est == "" || m == nil {
		return est
	}
	h, min := m[1], m[2]
	switch {
	case h != "" && min != "":
		return h + " h " + min
	case h != "":
		return h + " h"
	default:
		return min + " min"
	}
}
