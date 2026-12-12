package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/brain/braintest"
)

func TestObjectifsShowEachPillarsGoals(t *testing.T) {
	onMonday(t).Get("/goals").
		AssertOK().
		AssertInertia("Goals/Index").
		AssertProp("pillars.0.name", "Work").
		AssertProp("pillars.0.goals.0.id", "W-1").
		AssertProp("pillars.0.goals.0.pct", 25).
		AssertProp("pillars.0.goals.0.label", "En avance sur le plan").
		AssertProp("pillars.1.name", "Health")
}

func TestRecompensesShowTheBalanceKarmaAndTiers(t *testing.T) {
	onMonday(t).Get("/rewards").
		AssertOK().
		AssertInertia("Rewards/Index").
		AssertProp("wallet.balance", -15).
		AssertProp("wallet.karma", 25).
		AssertProp("lists.0.name", "Loisirs").
		AssertProp("lists.0.items.0.text", "Mario (58€)").
		AssertProp("tiers.0.text", "Switch 2 (492€)").
		AssertProp("tiers.0.karma", 100).
		AssertDontSee("Private done")
}

func TestAListItemIsAddedTickedAndMovedWithAnnuler(t *testing.T) {
	client, dir := writable(t)
	f := "resources/lists/Shopping.md"

	client.From("/lists").Post("/lists/items", url.Values{"file": {f}, "action": {"add"}, "text": {"Tea"}}).
		AssertFlash("toast.message", "Liste mise à jour : Tea")
	client.From("/lists").Post("/lists/items", url.Values{"file": {f}, "action": {"toggle"}, "n": {"0"}, "item": {"Milk"}})
	res := client.From("/lists").Post("/lists/items", url.Values{"file": {f}, "action": {"move"}, "n": {"3"}, "to": {"0"}, "item": {"Tea"}}).
		AssertProp("lists.1.items.0.text", "Tea")
	if got := braintest.Read(t, dir, f); !strings.HasPrefix(got, "# Shopping\n\n- [ ] Tea\n- [x] Milk [done:: 2026-12-07]\n") {
		t.Fatalf("file:\n%s", got)
	}
	head := braintest.Git(t, dir, "rev-parse", "HEAD")
	res.AssertFlash("toast.undo", head)
	client.From("/lists").Post("/undo", url.Values{"sha": {head}}).AssertProp("lists.1.items.3.text", "Tea")
}
