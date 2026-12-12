package brain_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/brain"
	"app/brain/braintest"
)

const roadmap = "projects/alpha/Roadmap.md"

func appendLine(line string) func(tx *brain.Tx) (brain.Change, error) {
	return func(tx *brain.Tx) (brain.Change, error) {
		text, err := tx.Read(roadmap)
		if err != nil {
			return brain.Change{}, err
		}
		if err := tx.Write(roadmap, text+line+"\n"); err != nil {
			return brain.Change{}, err
		}
		return brain.Change{Files: []string{roadmap}, Project: "alpha", Action: "add", Summary: line}, nil
	}
}

func TestAWriteMakesExactlyOneCockpitCommit(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)

	c, err := b.Apply(context.Background(), appendLine(`- [ ] Say "hi"`))
	if err != nil {
		t.Fatal(err)
	}
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "2" {
		t.Fatalf("commits = %s, want 2", got)
	}
	subject := braintest.Git(t, dir, "log", "-1", "--format=%s")
	if want := `done: alpha: cockpit add "- [ ] Say 'hi'"`; subject != want || c.Subject != want {
		t.Fatalf("subject = %q / %q, want %q", subject, c.Subject, want)
	}
	if c.SHA != braintest.Git(t, dir, "rev-parse", "HEAD") {
		t.Fatalf("sha = %q", c.SHA)
	}
	if st := braintest.Git(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("tree not clean: %q", st)
	}
}

func TestTheSubjectCutsLongSummaries(t *testing.T) {
	got := brain.Subject(brain.Change{Project: "p", Action: "done", Summary: strings.Repeat("é", 80)})
	if want := `done: p: cockpit done "` + strings.Repeat("é", 57) + `..."`; got != want {
		t.Fatalf("%q", got)
	}
}

func TestAWriteOnAFileEditedOutsideIsRefusedAndTheFileStays(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	file := filepath.Join(dir, roadmap)
	edited := braintest.Read(t, dir, roadmap) + "- [ ] Agent is typing\n"
	if err := os.WriteFile(file, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := b.Apply(context.Background(), appendLine("- [ ] From the cockpit"))
	if !errors.Is(err, brain.ErrEditedOutside) {
		t.Fatalf("err = %v, want ErrEditedOutside", err)
	}
	if got := braintest.Read(t, dir, roadmap); got != edited {
		t.Fatalf("file changed:\n%s", got)
	}
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}

func TestAFailedWritePutsBackEveryFileItTouched(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	before := braintest.Read(t, dir, roadmap)

	_, err := b.Apply(context.Background(), func(tx *brain.Tx) (brain.Change, error) {
		if err := tx.Write(roadmap, "broken"); err != nil {
			return brain.Change{}, err
		}
		if err := tx.Write("projects/gamma/new/Roadmap.md", "new"); err != nil {
			return brain.Change{}, err
		}
		return brain.Change{}, errors.New("boom")
	})
	if err == nil {
		t.Fatal("no error")
	}
	if got := braintest.Read(t, dir, roadmap); got != before {
		t.Fatalf("not restored: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "projects/gamma")); !os.IsNotExist(err) {
		t.Fatalf("created folder left behind: %v", err)
	}
	if st := braintest.Git(t, dir, "status", "--porcelain"); st != "" {
		t.Fatalf("tree not clean: %q", st)
	}
}

func TestAWriteRefusesPathsOutOfTheBrain(t *testing.T) {
	b := brain.New(braintest.Copy(t), false)
	for _, p := range []string{"../escape.md", "/etc/passwd", ".git/config", "a/../../b.md"} {
		_, err := b.Apply(context.Background(), func(tx *brain.Tx) (brain.Change, error) {
			return brain.Change{Files: []string{p}}, tx.Write(p, "x")
		})
		if !errors.Is(err, brain.ErrInvalid) {
			t.Errorf("%s: err = %v", p, err)
		}
	}
}

func TestUndoRevertsACockpitCommit(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	before := braintest.Read(t, dir, roadmap)
	c, err := b.Apply(context.Background(), appendLine("- [ ] Undo me"))
	if err != nil {
		t.Fatal(err)
	}

	u, err := b.Undo(context.Background(), c.SHA[:12])
	if err != nil {
		t.Fatal(err)
	}
	if got := braintest.Read(t, dir, roadmap); got != before {
		t.Fatalf("not undone: %q", got)
	}
	if want := `done: alpha: cockpit undo "add "- [ ] Undo me""`; strings.ReplaceAll(u.Subject, "'", `"`) != want {
		t.Fatalf("subject = %q", u.Subject)
	}
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "3" {
		t.Fatalf("commits = %s, want 3 (history kept)", got)
	}
}

func TestUndoRefusesACommitTheCockpitDidNotMake(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	head := braintest.Git(t, dir, "rev-parse", "HEAD")

	for _, sha := range []string{head, "not-a-sha", "0123456789abcdef"} {
		if _, err := b.Undo(context.Background(), sha); !errors.Is(err, brain.ErrNotCockpit) {
			t.Errorf("%s: err = %v, want ErrNotCockpit", sha, err)
		}
	}
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}

func TestAWriteThatChangesNothingMakesNoCommit(t *testing.T) {
	dir := braintest.Copy(t)
	b := brain.New(dir, false)
	c, err := b.Apply(context.Background(), func(tx *brain.Tx) (brain.Change, error) {
		text, _ := tx.Read(roadmap)
		return brain.Change{Files: []string{roadmap}, Project: "alpha", Action: "edit"}, tx.Write(roadmap, text)
	})
	if err != nil || c.SHA != "" {
		t.Fatalf("commit = %+v, err = %v", c, err)
	}
	if got := braintest.Git(t, dir, "rev-list", "--count", "HEAD"); got != "1" {
		t.Fatalf("commits = %s", got)
	}
}

func writeFile(dir, file, text string) error {
	return os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644)
}
