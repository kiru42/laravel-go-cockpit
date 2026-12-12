package brain_test

import (
	"testing"

	"app/brain"
	"app/brain/braintest"
)

func TestTheEveningRecapSaysWhatWasDoneWhatIsLeftAndAsksTheMood(t *testing.T) {
	p := brain.EveningRecap([]string{"A", "B", "C", "D"}, []string{"Stretch"}, false)
	if p.Title != "🌙 Récap du soir" || p.Body != "✅ 4 faites : A, B, C +1\n🔁 Encore : Stretch\n🙂 Humeur ?" {
		t.Fatalf("%+v", p)
	}
	if p := brain.EveningRecap([]string{"A"}, nil, true); p.Body != "✅ 1 faite : A" {
		t.Fatalf("%q", p.Body)
	}
	if brain.EveningRecap(nil, nil, true) != nil {
		t.Fatal("nothing to say: no push")
	}
	if got := brain.ShortName("", "Read the long book about the history of everything: chapter 2"); got != "Read the long book about the…" {
		t.Fatalf("%q", got)
	}
}

func TestTheRecapReadsTheBrain(t *testing.T) {
	p, err := brain.New(braintest.Fixture(), false).Recap(monday)
	if err != nil || p == nil {
		t.Fatal(err)
	}
	if p.Body != "🔁 Encore : Daily standup, Walk 10,000 steps, Stretch\n🙂 Humeur ?" {
		t.Fatalf("%q", p.Body)
	}
}
