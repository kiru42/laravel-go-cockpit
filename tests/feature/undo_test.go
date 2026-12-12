package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/brain"
	"app/brain/braintest"
)

// writable is a client on a fresh git copy of the fixture brain, and that copy's folder.
func writable(t *testing.T) (*laraveltest.Client, string) {
	dir := braintest.Copy(t)
	return onMonday(t, laraveltest.Env(map[string]string{"BRAIN_PATH": dir})), dir
}

func TestAnnulerUndoesACockpitCommit(t *testing.T) {
	client, dir := writable(t)
	before := braintest.Read(t, dir, "projects/alpha/Roadmap.md")
	c, err := brain.New(dir, false).Apply(context.Background(), func(tx *brain.Tx) (brain.Change, error) {
		f := "projects/alpha/Roadmap.md"
		return brain.Change{Files: []string{f}, Project: "alpha", Action: "add", Summary: "x"}, tx.Write(f, before+"- [ ] x\n")
	})
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/undo", url.Values{"sha": {c.SHA}}).AssertRedirect("/").AssertFlash("toast.message", "Annulé.")

	if got := braintest.Read(t, dir, "projects/alpha/Roadmap.md"); got != before {
		t.Fatalf("not undone: %q", got)
	}
}

func TestAnnulerRefusesACommitNotFromTheCockpit(t *testing.T) {
	client, dir := writable(t)
	head := braintest.Git(t, dir, "rev-parse", "HEAD")

	client.Post("/undo", url.Values{"sha": {head}}).
		AssertRedirect("/").
		AssertFlash("toast.error", "Ce changement ne vient pas du cockpit : rien n'a été annulé.")

	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}
