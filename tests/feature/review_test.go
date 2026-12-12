package feature_test

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"app/brain/braintest"
)

// commitAt appends text to a brain file and commits it on the given day.
func commitAt(t *testing.T, dir, file, text, day string) {
	t.Helper()
	p := filepath.Join(dir, file)
	old, _ := os.ReadFile(p)
	if err := os.WriteFile(p, append(old, []byte(text)...), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "--", file}, {"-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "-m", "hand edit"}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+day+"T10:00:00Z", "GIT_COMMITTER_DATE="+day+"T10:00:00Z")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
}

func TestEchangerTicksTheRewardAndLogsThePointsInOneCommitWithAnnuler(t *testing.T) {
	client, dir := writable(t)
	jeux, log := "resources/lists/Jeux.md", "resources/lists/Points Log.md"
	redeem := url.Values{"file": {jeux}, "n": {"1"}, "item": {"Mario (58€)"}}

	client.From("/rewards").Post("/rewards/redemptions", redeem).
		AssertFlash("toast.error", "Pas assez de points pour cet échange.")
	client.From("/rewards").Post("/rewards/redemptions", url.Values{"file": {jeux}, "n": {"0"}, "item": {"Switch 2 (492€)"}}).
		AssertFlash("toast.error", "Cette demande n'est pas valide.")

	commitAt(t, dir, log, "- 2026-12-02 · +300 · Bonus · Test\n", "2026-12-02")
	before := braintest.Git(t, dir, "rev-list", "--count", "HEAD")
	res := client.From("/rewards").Post("/rewards/redemptions", redeem).
		AssertFlash("toast.message", "Échangé : Mario (58€) (-232 pts)").
		AssertProp("wallet.balance", 53)
	if got := braintest.Read(t, dir, jeux); !strings.Contains(got, "- [x] Mario (58€) [done:: 2026-12-07]\n") {
		t.Fatalf("list:\n%s", got)
	}
	if got := braintest.Read(t, dir, log); !strings.HasSuffix(got, "- 2026-12-07 · -232 · Loisirs · Mario (58€)\n") {
		t.Fatalf("log:\n%s", got)
	}
	if after := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); after == before {
		t.Fatal("no commit")
	}
	head := braintest.Git(t, dir, "rev-parse", "HEAD")
	if files := braintest.Git(t, dir, "show", "--name-only", "--format=", head); strings.Count(files, "\n") != 1 {
		t.Fatalf("one commit, two files: %q", files)
	}
	res.AssertFlash("toast.undo", head)
	client.From("/rewards").Post("/undo", url.Values{"sha": {head}}).AssertProp("wallet.balance", 285)
}

func TestRevueListsOldTodosAndBrainLinesToFix(t *testing.T) {
	client, dir := writable(t)
	f := "projects/alpha/Roadmap.md"
	commitAt(t, dir, f, "- [ ] Old idea [est:: 10m]\n- [ ] Old but kept [kept:: 2026-12-01]\n", "2026-10-01")
	commitAt(t, dir, f, "- [ ] Bad slot [slot:: whenever]\n- [ ] Bad when [every:: day] [when:: lunchtime]\n- [ ] Unknown goal [goal:: Z-9]\n", "2026-12-06")

	client.Get("/review").
		AssertOK().
		AssertInertia("Review/Index").
		AssertProp("triage.total", 1).
		AssertProp("triage.items.0.text", "Old idea").
		AssertProp("triage.items.0.days", 67).
		AssertProp("issues.0.text", "Bad slot").
		AssertProp("issues.0.problem", "moment de la journée illisible : whenever").
		AssertProp("issues.1.text", "Bad when").
		AssertProp("issues.1.problem", "moment de la journée illisible : lunchtime").
		AssertProp("issues.2.text", "Unknown goal").
		AssertProp("issues.2.problem", "objectif inconnu : Z-9").
		AssertProp("issues.2.folder", "Projet Alpha")
}
