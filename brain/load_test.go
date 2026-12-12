package brain_test

import (
	"testing"

	"app/brain"
	"app/brain/braintest"
)

func TestTheLoadOfADayCountsTodosLateRoutinesAgainstTheFreeTime(t *testing.T) {
	p, err := brain.New(braintest.Fixture(), false).Planner(monday)
	if err != nil {
		t.Fatal(err)
	}
	l := p.Day(monday)
	// todos 15m + 5m, late 30m (overdue report), routines: stretch 10m + walk 30m (2d, due today)
	if l.Todos != 50 || l.Late != 30 || l.LateCount != 1 || l.Routines != 40 || l.Cap != 360 || l.Total != 90 {
		t.Fatalf("%+v", l)
	}
	if l.Phrase != "1h prévues · 30 min en retard · 6h libres · reste 4h30" || l.Level != "ok" || l.Figure != "1h30 / 6h" {
		t.Fatalf("phrase %q level %q figure %q", l.Phrase, l.Level, l.Figure)
	}
	// a dated override (30m); the walk (every 2 days) comes back on Wednesday
	tue := p.Day(monday.AddDays(1))
	if tue.Cap != 30 || tue.Routines != 10 || tue.Level != "ok" {
		t.Fatalf("tuesday %+v", tue)
	}
	wed := p.Day(monday.AddDays(2))
	if wed.Routines != 40 || wed.Cap != 120 {
		t.Fatalf("wednesday %+v", wed)
	}
}

func TestLoadLevels(t *testing.T) {
	for _, c := range []struct {
		total, cap int
		want       string
	}{{90, 100, "ok"}, {100, 100, "high"}, {101, 100, "over"}, {10, 0, "over"}, {0, 0, "ok"}} {
		if got := brain.Level(c.total, c.cap); got != c.want {
			t.Errorf("%d/%d = %s, want %s", c.total, c.cap, got, c.want)
		}
	}
}

func TestTheNextTaskIsTheBestScoredOpenTodoOfActiveProjects(t *testing.T) {
	p, err := brain.New(braintest.Fixture(), false).Planner(monday)
	if err != nil {
		t.Fatal(err)
	}
	next, why, ok := p.Next()
	if !ok || next.Text != "Write the overdue report" || len(why) != 1 || why[0] != "en retard" {
		t.Fatalf("%v %v %v", next.Text, why, ok)
	}
}
