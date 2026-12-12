package brain

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"go.laravel.com/date"
)

func fixture(t *testing.T, showPrivate bool) *Brain {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return New(filepath.Join(filepath.Dir(file), "..", "tests", "fixtures", "brain"), showPrivate)
}

func day(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestParseTodoReadsTextAndFields(t *testing.T) {
	todo, ok := ParseTodo("- [ ] Write the overdue report [goal:: W-1] [due:: 2026-12-01] [est:: 30m]")
	if !ok {
		t.Fatal("expected an open todo")
	}
	if todo.Text != "Write the overdue report" || todo.Due != "2026-12-01" || todo.Est != "30m" || todo.Goal != "W-1" {
		t.Errorf("got %+v", todo)
	}
}

func TestParseTodoSkipsDoneRoutinesSubtasksAndProse(t *testing.T) {
	for _, line := range []string{
		"- [x] Already done [due:: 2026-11-01]",
		"- [ ] Daily standup [every:: day]",
		"  - [ ] Subtask stays out [due:: 2026-12-02]",
		"Some prose - [ ] not a todo",
		"## Heading",
	} {
		if _, ok := ParseTodo(line); ok {
			t.Errorf("%q should not be an open todo", line)
		}
	}
}

func TestDuePeriods(t *testing.T) {
	cases := []struct{ due, start, end string }{
		{"2026-12-07", "2026-12-07", "2026-12-07"},
		{"2026-11", "2026-11-01", "2026-11-30"},
		{"2027-Q1", "2027-01-01", "2027-03-31"},
		{"2027", "2027-01-01", "2027-12-31"},
	}
	for _, c := range cases {
		start, end, ok := Period(c.due)
		if !ok || start.String() != c.start || end.String() != c.end {
			t.Errorf("Period(%q) = %v %v %v, want %s %s", c.due, start, end, ok, c.start, c.end)
		}
	}
	if _, _, ok := Period("soon"); ok {
		t.Error("an unreadable due has no period")
	}
}

func TestDueLabelsSpeakFrench(t *testing.T) {
	today := day(t, "2026-12-07")
	cases := map[string]string{
		"2026-12-07": "7 déc.",
		"2027-01-15": "15 janv. 2027",
		"2026-11":    "nov. 2026",
		"2027-Q1":    "T1 2027",
		"2027":       "2027",
	}
	for due, want := range cases {
		if got := DueLabel(due, today); got != want {
			t.Errorf("DueLabel(%q) = %q, want %q", due, got, want)
		}
	}
}

func TestEstimateLabel(t *testing.T) {
	cases := map[string]string{"30m": "30 min", "2h": "2 h", "1h30m": "1 h 30", "": "", "1h30": "1 h 30"}
	for est, want := range cases {
		if got := EstimateLabel(est); got != want {
			t.Errorf("EstimateLabel(%q) = %q, want %q", est, got, want)
		}
	}
}

func TestPrivateParts(t *testing.T) {
	for _, p := range []string{"areas/family/Roadmap.md", "areas/kids/About.md", "areas/finance", "projects/legal/x.md", "resources/identity/Passport.md"} {
		if !IsPrivate(p) {
			t.Errorf("%s should be private", p)
		}
	}
	for _, p := range []string{"areas/health/About.md", "areas/familyish/About.md", "projects/alpha"} {
		if IsPrivate(p) {
			t.Errorf("%s should not be private", p)
		}
	}
}

func TestFoldersListAreasAndProjectsWithoutPrivateOnes(t *testing.T) {
	folders, err := fixture(t, false).Folders()
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]Folder{}
	for _, f := range folders {
		got[f.Path] = f
	}
	if len(got) != 3 {
		t.Fatalf("want alpha, beta and health, got %+v", folders)
	}

	alpha := got["projects/alpha"]
	if alpha.Kind != "project" || alpha.Title != "Projet Alpha" || alpha.Summary != "Le projet alpha, un projet de test" || alpha.Status != "active" || alpha.Open != 5 {
		t.Errorf("alpha = %+v", alpha)
	}
	beta := got["projects/beta"]
	if beta.Title != "Beta — a paused project" || beta.Summary != "A paused project without French fields." || beta.Status != "paused" {
		t.Errorf("beta = %+v", beta)
	}
	if got["areas/health"].Kind != "area" || got["areas/health"].Title != "Santé" {
		t.Errorf("health = %+v", got["areas/health"])
	}
}

func TestFoldersShowPrivateOnRequest(t *testing.T) {
	folders, err := fixture(t, true).Folders()
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 5 {
		t.Errorf("want 5 folders with the private ones, got %d", len(folders))
	}
}

func TestAgendaSortsAndBucketsOpenTodos(t *testing.T) {
	todos, err := fixture(t, false).Todos()
	if err != nil {
		t.Fatal(err)
	}
	a := Plan(todos, day(t, "2026-12-07"))

	texts := func(ts []Todo) string {
		var s []string
		for _, t := range ts {
			s = append(s, t.Text)
		}
		return strings.Join(s, " | ")
	}
	if got := texts(a.Overdue); got != "Month deadline | Write the overdue report" {
		t.Errorf("overdue = %s", got)
	}
	if got := texts(a.Today); got != "Book the doctor | Call the bank today" {
		t.Errorf("today = %s", got)
	}
	if got := texts(a.Upcoming); got != "Ship the beta | Plan the quarter" {
		t.Errorf("upcoming = %s", got)
	}
	if a.Undated != 1 {
		t.Errorf("undated = %d", a.Undated)
	}
	if a.Today[1].Folder != "projects/alpha" || a.Today[1].FolderTitle != "Projet Alpha" {
		t.Errorf("today[1] = %+v", a.Today[1])
	}
}

func TestTodosLeavePrivateAndArchivedOut(t *testing.T) {
	todos, err := fixture(t, false).Todos()
	if err != nil {
		t.Fatal(err)
	}
	for _, td := range todos {
		if strings.Contains(td.Text, "secret") || strings.Contains(td.Text, "Archived") {
			t.Errorf("%q should be hidden", td.Text)
		}
	}
}

func TestNoteRendersMarkdownWithInAppLinks(t *testing.T) {
	note, err := fixture(t, false).Note("resources/reference/Guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "Guide" {
		t.Errorf("title = %q", note.Title)
	}
	for _, want := range []string{"<strong>bold</strong>", "<li>one</li>", `href="/notes?path=projects%2Falpha%2FAbout.md"`, `href="https://example.com"`, "<table>"} {
		if !strings.Contains(note.HTML, want) {
			t.Errorf("html misses %s:\n%s", want, note.HTML)
		}
	}
	for _, bad := range []string{"<script", "type: reference", "<h1"} {
		if strings.Contains(note.HTML, bad) {
			t.Errorf("html should not hold %s", bad)
		}
	}
}

func TestNoteRefusesUnsafeAndPrivatePaths(t *testing.T) {
	b := fixture(t, false)
	for _, p := range []string{"../README.md", "/etc/passwd", "areas/health/files/Secret scan.md", "areas/family/About.md", "resources/identity/Passport.md", "projects/alpha", ".git/config", "projects/alpha/../../../x.md"} {
		if _, err := b.Note(p); !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrInvalid) {
			t.Errorf("Note(%q) = %v, want a refusal", p, err)
		}
	}
	if _, err := b.Note("projects/alpha/Nope.md"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing note: %v", err)
	}
	if _, err := fixture(t, true).Note("areas/family/About.md"); err != nil {
		t.Errorf("private note with show private: %v", err)
	}
}
