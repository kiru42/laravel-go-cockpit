package brain_test

import (
	"context"
	"strings"
	"testing"

	"app/brain"
	"app/brain/braintest"
)

func TestANPerWeekRoutineIsDueOnlyUntilNCheckInsSinceMonday(t *testing.T) {
	// Wednesday 2026-12-09; 2 check-ins last week do not count
	wed := monday.AddDays(2)
	r := brain.Status("3/week", []string{"2026-12-03", "2026-12-04", "2026-12-07", "2026-12-08"}, nil, wed)
	if !r.DueToday || r.Progress.Count != 2 || r.Progress.Target != 3 {
		t.Fatalf("2 of 3: %+v %+v", r, r.Progress)
	}
	r = brain.Status("3/week", []string{"2026-12-07", "2026-12-08", "2026-12-09"}, nil, wed)
	if r.DueToday || !r.DoneToday {
		t.Fatalf("3 of 3: %+v", r)
	}
	// an excused day lowers the target
	r = brain.Status("3/week", []string{"2026-12-07", "2026-12-08"}, []string{"2026-12-09"}, wed)
	if r.DueToday || r.Progress.Target != 2 {
		t.Fatalf("skip: %+v %+v", r, r.Progress)
	}
}

func TestScheduledAndIntervalRoutines(t *testing.T) {
	if r := brain.Status("tue", nil, nil, monday); r.DueToday || r.Cadence != "le mardi" {
		t.Fatalf("tue on monday: %+v", r)
	}
	if r := brain.Status("mon,thu", nil, nil, monday); !r.DueToday || r.Cadence != "lun, jeu" {
		t.Fatalf("mon,thu: %+v", r)
	}
	if r := brain.Status("2d", []string{"2026-12-06"}, nil, monday); r.DueToday {
		t.Fatalf("2d done yesterday: %+v", r)
	}
	if r := brain.Status("2d", []string{"2026-12-05"}, nil, monday); !r.DueToday || r.Cadence != "un jour sur deux" {
		t.Fatalf("2d done 2 days ago: %+v", r)
	}
	// never miss twice: one miss keeps the streak (grace), the second resets it
	r := brain.Status("day", []string{"2026-12-04", "2026-12-05"}, nil, monday)
	if r.Streak != 2 || !r.Grace {
		t.Fatalf("one miss: %+v", r)
	}
	if r := brain.Status("day", []string{"2026-12-04"}, nil, monday); r.Streak != 0 {
		t.Fatalf("two misses: %+v", r)
	}
}

func TestPartsOfTheDay(t *testing.T) {
	for in, want := range map[string]string{"": "anytime", "matin": "morning", "soir": "evening", "20:00": "evening", "14h": "afternoon", "après-midi": "afternoon", "weird": "anytime"} {
		if got := brain.PartOf(in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}

func TestACheckInAddsALineToTheRoutineLogAndCanBeUndone(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	rs, err := b.Routines(monday)
	if err != nil || len(rs) == 0 {
		t.Fatalf("routines: %v %v", rs, err)
	}
	var r brain.Routine
	for _, x := range rs {
		if x.Text == "Daily standup" {
			r = x
		}
	}
	if !r.DueToday || r.DoneToday || r.Part != "anytime" {
		t.Fatalf("before: %+v", r)
	}

	c, err := b.CheckIn(context.Background(), brain.TodoRef{ID: r.ID, Hash: r.Hash}, monday, true)
	if err != nil {
		t.Fatal(err)
	}
	log := braintest.Read(t, dir, "projects/alpha/Routine Log.md")
	if !strings.HasPrefix(log, "# Routine Log\n") || !strings.Contains(log, "\n- 2026-12-07 · Daily standup\n") {
		t.Fatalf("log:\n%s", log)
	}
	if c.Subject != `done: alpha: cockpit check-in "Daily standup ✓ 2026-12-07"` {
		t.Fatalf("subject %q", c.Subject)
	}
	rs, _ = b.Routines(monday)
	for _, x := range rs {
		if x.Text == "Daily standup" && !x.DoneToday {
			t.Fatal("not done after check-in")
		}
	}
	if _, err := b.Undo(context.Background(), c.SHA); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CheckIn(context.Background(), refOf(t, b, "Ship the beta"), monday, true); err == nil {
		t.Fatal("a todo is not a routine")
	}
}
