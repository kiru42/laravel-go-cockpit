package brain_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"app/brain"
	"app/brain/braintest"
)

func TestTheWalletCountsEarningsCappedPerDayMinusSpending(t *testing.T) {
	w, err := brain.New(braintest.Fixture(), false).Wallet(monday)
	if err != nil {
		t.Fatal(err)
	}
	// 10 (done todo) + 5 (check-in) + 10 (private done todo, counted but never shown) - 40 spent
	if w.Karma != 25 || w.Balance != -15 {
		t.Fatalf("%+v", w)
	}
	for _, e := range w.Recent {
		if strings.Contains(e.Text, "Private") {
			t.Fatal("private text shown")
		}
	}
	if got := brain.TodoPoints("1h30", []string{"F-1"}, false); got != 30 {
		t.Fatalf("todo points %d", got)
	}
	if got := brain.TodoPoints("3h", nil, false); got != 30 {
		t.Fatalf("estimate bonus capped: %d", got)
	}
}

func TestRewardListsPriceTheirItems(t *testing.T) {
	lists, err := brain.New(braintest.Fixture(), false).Lists()
	if err != nil || len(lists) != 2 {
		t.Fatalf("%v %v", lists, err)
	}
	jeux := lists[0]
	if jeux.Name != "Loisirs" || !jeux.Rewards || *jeux.Items[0].Karma != 100 || jeux.Items[0].Text != "Switch 2 (492€)" {
		t.Fatalf("%+v", jeux)
	}
	if *jeux.Items[1].Price != 232 || *jeux.Items[2].Price != 40 || !jeux.Items[2].Done {
		t.Fatalf("prices %+v", jeux.Items)
	}
	if e, ok := brain.Euros("Billet (1 234,50 €)"); !ok || e != 1234.5 {
		t.Fatalf("euros %v", e)
	}
}

func TestListItemsAreAddedTickedAndMovedInTheBrain(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	ctx := context.Background()
	f := "resources/lists/Shopping.md"

	if _, err := b.ChangeList(ctx, f, brain.ListOp{Action: "add", Text: "Tea [x]"}, monday); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ChangeList(ctx, f, brain.ListOp{Action: "toggle", N: 0, Item: "Milk"}, monday); err != nil {
		t.Fatal(err)
	}
	c, err := b.ChangeList(ctx, f, brain.ListOp{Action: "move", N: 3, To: 0, Item: "Tea x"}, monday)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Shopping\n\n- [ ] Tea x\n- [x] Milk [done:: 2026-12-07]\n- [ ] Bread\n- [ ] Eggs\n"
	if got := braintest.Read(t, dir, f); got != want {
		t.Fatalf("got\n%s", got)
	}
	if c.Subject != `done: lists: cockpit list "move Tea x to 1"` {
		t.Fatalf("subject %q", c.Subject)
	}
	if _, err := b.ChangeList(ctx, f, brain.ListOp{Action: "toggle", N: 1, Item: "Bread"}, monday); !errors.Is(err, brain.ErrStale) {
		t.Fatalf("stale: %v", err)
	}
	if _, err := b.ChangeList(ctx, "resources/lists/Points Log.md", brain.ListOp{Action: "add", Text: "x"}, monday); !errors.Is(err, brain.ErrInvalid) {
		t.Fatalf("points log: %v", err)
	}
}

func TestGoalsShowTheirProgressAndDrift(t *testing.T) {
	goals, err := brain.New(braintest.Fixture(), false).Goals(monday)
	if err != nil || len(goals) != 3 {
		t.Fatalf("%v %v", goals, err)
	}
	w1 := goals[0]
	if w1.Pillar != "Work" || w1.Title != "Ship the releases" || w1.Current != 1 || w1.Target != 4 || w1.Open != 1 || w1.State != "ahead" {
		t.Fatalf("%+v", w1)
	}
	if !goals[1].Paused || goals[1].State != "" {
		t.Fatalf("paused %+v", goals[1])
	}
	if goals[2].Pillar != "Health" || !goals[2].Proposed {
		t.Fatalf("proposed %+v", goals[2])
	}
}
