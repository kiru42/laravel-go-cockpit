package brain_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/date"

	"app/brain"
	"app/brain/braintest"
)

var monday = date.Date{Year: 2026, Month: 12, Day: 7}

// refOf is the ref of the open todo whose text is text in the fixture copy.
func refOf(t *testing.T, b *brain.Brain, text string) brain.TodoRef {
	t.Helper()
	todos, err := b.Todos()
	if err != nil {
		t.Fatal(err)
	}
	for _, td := range todos {
		if td.Text == text {
			return brain.TodoRef{ID: td.ID, Hash: td.Hash}
		}
	}
	t.Fatalf("no todo %q", text)
	return brain.TodoRef{}
}

func lineWith(t *testing.T, dir, file, text string) string {
	t.Helper()
	for _, l := range strings.Split(braintest.Read(t, dir, file), "\n") {
		if strings.Contains(l, text) {
			return l
		}
	}
	return ""
}

func TestALineKeepsItsFieldsThroughParseAndFormat(t *testing.T) {
	for _, raw := range []string{
		"- [ ] Text [goal:: AI-11, F-2] [due:: 2026-11-30] [est:: 1h] [plan:: 2026-12-01] [slot:: soir] [status:: doing]",
		"- [x] Text [goal:: AI-11] [done:: 2026-11-10]",
		"- [ ] Walk [goal:: H-1] [every:: 2d] [when:: morning] [est:: 30m] [short:: Marche]",
		"  - [ ] Subtask [link:: https://example.com]",
		"- [ ] Unknown [foo:: bar] stays [due:: 2026]",
	} {
		l, ok := brain.ParseLine(raw)
		if !ok {
			t.Fatalf("not a line: %s", raw)
		}
		if got := l.Format(); got != raw {
			t.Errorf("\n got %s\nwant %s", got, raw)
		}
	}
}

func TestTickingWritesTheTodoAsDoneToday(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)

	c, err := b.Tick(context.Background(), refOf(t, b, "Call the bank today"), monday)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := lineWith(t, dir, roadmap, "Call the bank"), "- [x] Call the bank today [due:: 2026-12-07] [est:: 15m] [done:: 2026-12-07]"; got != want {
		t.Fatalf("line = %q", got)
	}
	if c.Subject != `done: alpha: cockpit done "Call the bank today"` {
		t.Fatalf("subject = %q", c.Subject)
	}
	todos, _ := b.Todos()
	for _, td := range todos {
		if td.Text == "Call the bank today" {
			t.Fatal("still open")
		}
	}
}

func TestTickingARepeatingTodoLeavesTheNextOne(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	c, err := b.AddTodo(context.Background(), brain.NewTodo{Folder: "projects/alpha", Text: "Pay rent 2026-12", Due: "2026-12-05"})
	if err != nil || c.SHA == "" {
		t.Fatal(err)
	}
	// a repeat is set by hand in the brain
	text := strings.Replace(braintest.Read(t, dir, roadmap), "[due:: 2026-12-05]", "[due:: 2026-12-05] [repeat:: monthly]", 1)
	writeAndCommit(t, dir, roadmap, text)

	if _, err := b.Tick(context.Background(), refOf(t, b, "Pay rent 2026-12"), monday); err != nil {
		t.Fatal(err)
	}
	got := braintest.Read(t, dir, roadmap)
	for _, want := range []string{
		"- [x] Pay rent 2026-12 [due:: 2026-12-05] [done:: 2026-12-07]\n- [ ] Pay rent 2027-01 [due:: 2027-01-05] [repeat:: monthly]",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in\n%s", want, got)
		}
	}
}

func TestPostponeFollowsTheCockpitRule(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	ctx := context.Background()

	// a due and no plan: the due moves
	if _, err := b.Postpone(ctx, refOf(t, b, "Ship the beta"), "2026-12-22", monday); err != nil {
		t.Fatal(err)
	}
	if got := lineWith(t, dir, roadmap, "Ship the beta"); got != "- [ ] Ship the beta [due:: 2026-12-22] [est:: 2h]" {
		t.Fatalf("due: %q", got)
	}
	// neither: a plan is created, never a deadline
	if _, err := b.Postpone(ctx, refOf(t, b, "Undated idea"), "2026-12-08", monday); err != nil {
		t.Fatal(err)
	}
	if got := lineWith(t, dir, roadmap, "Undated idea"); got != "- [ ] Undated idea [est:: 10m] [plan:: 2026-12-08]" {
		t.Fatalf("plan created: %q", got)
	}
	// a plan: the plan moves, the due stays
	if _, err := b.Postpone(ctx, refOf(t, b, "Undated idea"), "2026-12-09", monday); err != nil {
		t.Fatal(err)
	}
	if got := lineWith(t, dir, roadmap, "Undated idea"); got != "- [ ] Undated idea [est:: 10m] [plan:: 2026-12-09]" {
		t.Fatalf("plan moved: %q", got)
	}
	// never into the past
	if _, err := b.Postpone(ctx, refOf(t, b, "Undated idea"), "2026-12-06", monday); !errors.Is(err, brain.ErrBadInput) {
		t.Fatalf("past: %v", err)
	}
}

func TestAddingATodoWritesTheBrainFormatAfterTheLastTodo(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)

	c, err := b.AddTodo(context.Background(), brain.NewTodo{Folder: "projects/beta", Text: "  Send [the] invoice ", Due: "2026-12-15", Est: "45 min"})
	if err != nil {
		t.Fatal(err)
	}
	if got := lineWith(t, dir, "projects/beta/Roadmap.md", "invoice"); got != "- [ ] Send (the) invoice [due:: 2026-12-15] [est:: 45m]" {
		t.Fatalf("line = %q", got)
	}
	if c.Subject != `done: beta: cockpit add "Send (the) invoice"` {
		t.Fatalf("subject = %q", c.Subject)
	}
	for _, bad := range []brain.NewTodo{
		{Folder: "projects/beta", Text: "x", Due: "soon"},
		{Folder: "projects/beta", Text: "x", Est: "forever"},
		{Folder: "projects/beta", Text: "  "},
		{Folder: "areas/finance", Text: "private"},
		{Folder: "projects/nope", Text: "x"},
	} {
		if _, err := b.AddTodo(context.Background(), bad); !errors.Is(err, brain.ErrBadInput) {
			t.Errorf("%+v: err = %v", bad, err)
		}
	}
}

func TestEditingKeepsTheOtherFields(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)

	if _, err := b.EditTodo(context.Background(), refOf(t, b, "Write the overdue report"), brain.TodoEdit{Text: "Write the report", Due: "2026-12", Est: "1h"}); err != nil {
		t.Fatal(err)
	}
	if got := lineWith(t, dir, roadmap, "Write the report"); got != "- [ ] Write the report [goal:: W-1] [due:: 2026-12] [est:: 1h]" {
		t.Fatalf("line = %q", got)
	}
}

func TestAWriteOnALineThatChangedIsRefused(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	ref := refOf(t, b, "Ship the beta")
	writeAndCommit(t, dir, roadmap, strings.Replace(braintest.Read(t, dir, roadmap), "Ship the beta", "Ship the beta now", 1))

	if _, err := b.Tick(context.Background(), ref, monday); !errors.Is(err, brain.ErrStale) {
		t.Fatalf("err = %v, want ErrStale", err)
	}
	if _, err := b.Tick(context.Background(), brain.TodoRef{ID: "areas/finance/Roadmap.md#0", Hash: "x"}, monday); !errors.Is(err, brain.ErrInvalid) {
		t.Fatalf("private: err = %v", err)
	}
}

func writeAndCommit(t *testing.T, dir, file, text string) {
	t.Helper()
	if err := writeFile(dir, file, text); err != nil {
		t.Fatal(err)
	}
	braintest.Git(t, dir, "-c", "user.name=Agent", "-c", "user.email=agent@example.com", "commit", "-qam", "agent edit")
}

func TestMovesOfferTomorrowNextMondayAndTheEndOfTheWeek(t *testing.T) {
	got := brain.Moves(monday)
	if len(got) != 3 || got[0].Day != "2026-12-08" || got[1].Day != "2026-12-14" || got[2].Day != "2026-12-13" {
		t.Fatalf("monday: %+v", got)
	}
	sat := brain.Moves(date.Date{Year: 2026, Month: 12, Day: 12})
	if len(sat) != 2 || sat[0].Day != "2026-12-13" || sat[1].Day != "2026-12-14" {
		t.Fatalf("saturday: %+v", sat)
	}
}
