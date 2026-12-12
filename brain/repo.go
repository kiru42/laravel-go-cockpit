package brain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Errors of a write. The handlers turn ErrEditedOutside and ErrStale into 409, the others into 400.
var (
	ErrEditedOutside = errors.New("brain: file being edited outside the cockpit; try again in a moment")
	ErrStale         = errors.New("brain: changed on disk since it was loaded; reload")
	ErrNotCockpit    = errors.New("brain: not a cockpit change")
	ErrCannotUndo    = errors.New("brain: cannot undo, the file changed since")
	ErrBadInput      = errors.New("brain: invalid input")
)

// author: the brain's commits are the owner's, as with the TS cockpit.
var author = []string{"-c", "user.name=Cockpit", "-c", "user.email=owner@example.com", "-c", "commit.gpgsign=false"}

var cockpitSubject = regexp.MustCompile(`^done: ([^:]+): cockpit `)

// Change is what one write did: the files it wrote (the commit stages exactly these) and the commit naming.
type Change struct {
	Files   []string
	Project string
	Action  string
	Summary string
}

// Subject is the commit subject of a change: `done: <project>: cockpit <action> "<summary, 60 chars max>"`.
func Subject(c Change) string {
	short := c.Summary
	if r := []rune(short); len(r) > 60 {
		short = string(r[:57]) + "..."
	}
	return fmt.Sprintf(`done: %s: cockpit %s "%s"`, c.Project, c.Action, strings.ReplaceAll(short, `"`, "'"))
}

// Commit is what a write or an undo left in the brain's history.
type Commit struct {
	SHA     string `json:"sha"`
	Subject string `json:"subject"`
}

// Tx is one write in progress: it reads and writes brain files and remembers each file as it was before, so a
// failed write puts them back.
type Tx struct {
	root   string
	before map[string][]byte // nil: the file did not exist
	order  []string
	dirs   []string
}

// Read returns a brain file's text ("" and no error when it does not exist).
func (tx *Tx) Read(rel string) (string, error) {
	abs, err := tx.path(rel)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(abs)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(b), err
}

// Exists says whether a brain file exists.
func (tx *Tx) Exists(rel string) bool {
	abs, err := tx.path(rel)
	if err != nil {
		return false
	}
	_, err = os.Stat(abs)
	return err == nil
}

// Write replaces a brain file's text, creating it and its folders when missing.
func (tx *Tx) Write(rel, text string) error {
	abs, err := tx.path(rel)
	if err != nil {
		return err
	}
	if _, seen := tx.before[rel]; !seen {
		was, err := os.ReadFile(abs)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			was = nil
		case err != nil:
			return err
		case was == nil:
			was = []byte{}
		}
		tx.before[rel] = was
		tx.order = append(tx.order, rel)
	}
	if err := tx.mkdirs(filepath.Dir(abs)); err != nil {
		return err
	}
	return os.WriteFile(abs, []byte(text), 0o644)
}

func (tx *Tx) mkdirs(dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	if err := tx.mkdirs(filepath.Dir(dir)); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	tx.dirs = append(tx.dirs, dir)
	return nil
}

// path is the absolute path of a brain-relative file: no `..`, no absolute path, never inside `.git`.
func (tx *Tx) path(rel string) (string, error) {
	if rel == "" || strings.ContainsRune(rel, 0) || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") {
		return "", ErrInvalid
	}
	clean := path.Clean(rel)
	if clean != rel || clean == "." || strings.HasPrefix(clean, "../") || clean == ".." ||
		clean == ".git" || strings.HasPrefix(clean, ".git/") {
		return "", ErrInvalid
	}
	return filepath.Join(tx.root, filepath.FromSlash(clean)), nil
}

// restore puts every touched file back as it was (removing the ones the write created) and the folders it made.
func (tx *Tx) restore() {
	for _, rel := range tx.order {
		abs := filepath.Join(tx.root, filepath.FromSlash(rel))
		if was := tx.before[rel]; was == nil {
			_ = os.Remove(abs)
		} else {
			_ = os.WriteFile(abs, was, 0o644)
		}
	}
	for i := len(tx.dirs) - 1; i >= 0; i-- {
		_ = os.Remove(tx.dirs[i]) // only when empty
	}
}

// Apply runs one write under the brain's lock and makes exactly one commit of the files it reports. A write on a
// file that held changes not committed yet (being edited outside the cockpit) is refused with ErrEditedOutside and
// the file is left as it was; a write or commit that fails puts every file it touched back. A write that changed
// nothing makes no commit (zero Commit). The brain copy is never pushed (policy until the go/no-go).
func (b *Brain) Apply(ctx context.Context, write func(tx *Tx) (Change, error)) (Commit, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	tx := &Tx{root: b.Root, before: map[string][]byte{}}
	change, err := write(tx)
	if err != nil {
		tx.restore()
		return Commit{}, err
	}
	files := unique(change.Files)
	if len(files) == 0 {
		tx.restore()
		return Commit{}, nil
	}
	for _, f := range files {
		was, known := tx.before[f]
		if !known {
			continue
		}
		head, inHead := b.headBlob(ctx, f)
		if (was == nil && inHead) || (was != nil && (!inHead || !bytes.Equal(head, was))) {
			tx.restore()
			return Commit{}, ErrEditedOutside
		}
	}

	if _, err := b.git(ctx, append([]string{"add", "--"}, files...)...); err != nil {
		tx.restore()
		return Commit{}, err
	}
	if _, err := b.git(ctx, append([]string{"diff", "--cached", "--quiet", "--"}, files...)...); err == nil {
		tx.restore()
		_, _ = b.git(ctx, append([]string{"reset", "-q", "--"}, files...)...)
		return Commit{}, nil
	}
	subject := Subject(Change{Project: change.Project, Action: change.Action, Summary: change.Summary})
	args := append(append([]string{}, author...), "commit", "--quiet", "--no-verify", "-m", subject, "--")
	if _, err := b.git(ctx, append(args, files...)...); err != nil {
		tx.restore()
		_, _ = b.git(ctx, append([]string{"reset", "-q", "--"}, files...)...)
		return Commit{}, err
	}
	sha, err := b.git(ctx, "rev-parse", "HEAD")
	return Commit{SHA: sha, Subject: subject}, err
}

var shaRe = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// Undo reverts one cockpit commit with a new commit `done: <project>: cockpit undo "…"`. A sha that is malformed,
// unknown or not the cockpit's is refused (ErrNotCockpit), and so is a commit whose files changed since (ErrCannotUndo).
func (b *Brain) Undo(ctx context.Context, sha string) (Commit, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !shaRe.MatchString(sha) {
		return Commit{}, ErrNotCockpit
	}
	full, err := b.git(ctx, "rev-parse", "--verify", "--quiet", sha+"^{commit}")
	if err != nil {
		return Commit{}, ErrNotCockpit
	}
	if _, err := b.git(ctx, "merge-base", "--is-ancestor", full, "HEAD"); err != nil {
		return Commit{}, ErrStale
	}
	subject, err := b.git(ctx, "log", "-1", "--format=%s", full)
	if err != nil {
		return Commit{}, err
	}
	m := cockpitSubject.FindStringSubmatch(subject)
	if m == nil {
		return Commit{}, ErrNotCockpit
	}
	if _, err := b.git(ctx, "revert", "--no-commit", full); err != nil {
		_, _ = b.git(ctx, "revert", "--abort")
		return Commit{}, ErrCannotUndo
	}
	what := cockpitSubject.ReplaceAllString(subject, "")
	if r := []rune(what); len(r) > 70 {
		what = string(r[:70])
	}
	undo := fmt.Sprintf(`done: %s: cockpit undo "%s"`, m[1], strings.ReplaceAll(what, `"`, "'"))
	args := append(append([]string{}, author...), "commit", "--quiet", "--no-verify", "-m", undo)
	if _, err := b.git(ctx, args...); err != nil {
		_, _ = b.git(ctx, "revert", "--abort")
		return Commit{}, err
	}
	head, err := b.git(ctx, "rev-parse", "HEAD")
	return Commit{SHA: head, Subject: undo}, err
}

// headBlob is a file's content in HEAD (false when HEAD has no such file).
func (b *Brain) headBlob(ctx context.Context, rel string) ([]byte, bool) {
	cmd := exec.CommandContext(ctx, "git", "-C", b.Root, "cat-file", "--filters", "HEAD:"+rel)
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

func (b *Brain) git(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", b.Root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func unique(files []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}
