package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/brain/braintest"
)

func asking(t *testing.T, extra map[string]string) *laraveltest.Client {
	env := map[string]string{"ASK_ENGINE": "fake", "ASK_FAKE_TEXT": "Les petites habitudes se cumulent [1]."}
	for k, v := range extra {
		env[k] = v
	}
	return onMonday(t, laraveltest.Env(env))
}

func TestAQuestionGetsAnAnswerCitingItsNotes(t *testing.T) {
	client := asking(t, nil)
	client.Get("/ask").AssertOK().AssertInertia("Ask/Index").AssertProp("configured", true)

	client.From("/ask").Post("/ask", url.Values{"question": {"what about habits?"}}).
		AssertFlash("answer.answer.text", "Les petites habitudes se cumulent [1].").
		AssertFlash("answer.answer.sources.0.path", "resources/reference/Books/Book - Atomic Habits.md").
		AssertProp("spentUsd", 0.001)
}

func TestAskingIsRefusedPastTheHourlyLimit(t *testing.T) {
	client := asking(t, map[string]string{"ASK_PER_HOUR": "2"})
	q := url.Values{"question": {"habits"}}
	client.From("/ask").Post("/ask", q)
	client.From("/ask").Post("/ask", q)
	client.From("/ask").Post("/ask", q).
		AssertFlash("toast.error", "Tu as déjà posé 2 questions dans l'heure : réessaie un peu plus tard.").
		AssertFlashMissing("answer")
}

func TestAskingIsRefusedPastTheMonthlyCap(t *testing.T) {
	client := asking(t, map[string]string{"ASK_CAP_CENTS": "0"})
	client.From("/ask").Post("/ask", url.Values{"question": {"habits"}}).
		AssertFlash("toast.error", "Plafond du mois atteint : plus de question payante avant le mois prochain.")
}

func TestWithoutAnEngineAskingSaysItIsNotSetUpAndNeverWrites(t *testing.T) {
	dir := braintest.Copy(t)
	client := onMonday(t, laraveltest.Env(map[string]string{"BRAIN_PATH": dir}))
	client.Get("/ask").AssertProp("configured", false)
	client.From("/ask").Post("/ask", url.Values{"question": {"habits"}}).
		AssertFlash("toast.error", "Demander au brain n'est pas branché sur cette instance.")
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}
