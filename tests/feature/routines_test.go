package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/brain/braintest"
)

func TestTheRoutinesPageGroupsTodaysRoutinesByPartOfTheDay(t *testing.T) {
	client := onMonday(t)

	client.Get("/routines").
		AssertOK().
		AssertInertia("Routines/Index").
		AssertProp("groups.0.label", "Matin").
		AssertProp("groups.0.routines.0.name", "Stretch").
		AssertProp("groups.1.label", "Après-midi").
		AssertProp("groups.2.label", "Soir").
		AssertProp("groups.3.label", "N'importe quand").
		AssertProp("groups.3.routines.0.name", "Daily standup").
		AssertProp("later.0.name", "Weekly review").
		AssertDontSee("Family dinner")
}

func TestValidatingARoutineWritesTheRoutineLog(t *testing.T) {
	client, dir := writable(t)
	var ref url.Values
	for i, l := range strings.Split(braintest.Read(t, dir, alpha), "\n") {
		if strings.Contains(l, "Daily standup") {
			ref = url.Values{"id": {alpha + "#" + itoa(i)}, "hash": {hash(l)}, "done": {"1"}}
		}
	}

	client.From("/routines").Post("/checkins", ref).
		AssertFlash("toast.message", "Validée : Daily standup").
		AssertProp("groups.3.routines.0.doneToday", true)
	if !strings.Contains(braintest.Read(t, dir, "projects/alpha/Routine Log.md"), "- 2026-12-07 · Daily standup\n") {
		t.Fatal("no log line")
	}
}
