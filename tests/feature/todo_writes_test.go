package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/brain/braintest"
)

const alpha = "projects/alpha/Roadmap.md"

func todoRef(t *testing.T, dir, text string) url.Values {
	t.Helper()
	for i, l := range strings.Split(braintest.Read(t, dir, alpha), "\n") {
		if strings.HasPrefix(l, "- [ ] "+text+" ") {
			return url.Values{"id": {alpha + "#" + itoa(i)}, "hash": {hash(l)}}
		}
	}
	t.Fatalf("no line %q", text)
	return nil
}

func TestTickingATodoWritesItDoneAndOffersAnnuler(t *testing.T) {
	client, dir := writable(t)

	res := client.Post("/completions", todoRef(t, dir, "Call the bank today")).
		AssertRedirect("/").
		AssertFlash("toast.message", "Fait : Call the bank today")
	if !strings.Contains(braintest.Read(t, dir, alpha), "- [x] Call the bank today [due:: 2026-12-07] [est:: 15m] [done:: 2026-12-07]") {
		t.Fatal("not written done")
	}
	res.AssertProp("todayTodos.0.text", "Book the doctor")
	head := braintest.Git(t, dir, "rev-parse", "HEAD")
	res.AssertFlash("toast.undo", head)

	client.Post("/undo", url.Values{"sha": {head}}).AssertProp("todayTodos.1.text", "Call the bank today")
}

func TestCreatingATodoAddsItToTheProject(t *testing.T) {
	client, dir := writable(t)

	client.Post("/todos", url.Values{"folder": {"projects/beta"}, "text": {"Send the invoice"}, "due": {"2026-12-15"}, "est": {"45m"}}).
		AssertRedirect("/").
		AssertFlash("toast.message", "Ajoutée : Send the invoice")
	if !strings.Contains(braintest.Read(t, dir, "projects/beta/Roadmap.md"), "- [ ] Send the invoice [due:: 2026-12-15] [est:: 45m]\n") {
		t.Fatal("not added")
	}
}

func TestCreatingATodoRefusesABadDue(t *testing.T) {
	client, dir := writable(t)

	client.Post("/todos", url.Values{"folder": {"projects/beta"}, "text": {"x"}, "due": {"bientôt"}}).
		AssertRedirect("/").
		AssertFlash("toast.error", "Cette demande n'est pas valide.")
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}

func TestPostponingMovesTheDue(t *testing.T) {
	client, dir := writable(t)

	ref := todoRef(t, dir, "Ship the beta")
	ref.Set("day", "2026-12-22")
	client.Post("/postponements", ref).AssertFlash("toast.message", "Reportée au 22 déc. : Ship the beta")
	if !strings.Contains(braintest.Read(t, dir, alpha), "- [ ] Ship the beta [due:: 2026-12-22] [est:: 2h]") {
		t.Fatal("not moved")
	}
}

func TestEditingATodoRewritesIt(t *testing.T) {
	client, dir := writable(t)

	ref := todoRef(t, dir, "Ship the beta")
	ref.Set("text", "Ship the beta v2")
	ref.Set("due", "2027-01")
	ref.Set("est", "3h")
	client.Put("/todos", ref).AssertFlash("toast.message", "Modifiée : Ship the beta v2")
	if !strings.Contains(braintest.Read(t, dir, alpha), "- [ ] Ship the beta v2 [due:: 2027-01] [est:: 3h]") {
		t.Fatal("not edited")
	}
}

func TestAStaleTodoIsRefusedWithAPlainReason(t *testing.T) {
	client, _ := writable(t)

	client.Post("/completions", url.Values{"id": {alpha + "#4"}, "hash": {"000000000000"}}).
		AssertFlash("toast.error", "La page n'était plus à jour : recharge et réessaie.")
}
