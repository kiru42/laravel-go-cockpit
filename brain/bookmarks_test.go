package brain

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const bmSrc = `# Bookmarks

- [Root](https://root.example)

## 0 INBOX

- [A](https://a.example)

## 3 RESOURCES

### Tech

- [B \[beta\]](https://b.example/x\(1\)) [goal:: W-1, H-2] [project:: projects/alpha] [problem:: 2] note
* [C](https://c.example) [pin:: true]
`

func TestParseBookmarksReadsFoldersAndFields(t *testing.T) {
	items, folders := ParseBookmarks(bmSrc)
	if len(items) != 4 || len(folders) != 3 {
		t.Fatalf("items %d folders %d", len(items), len(folders))
	}
	b := items[2]
	if b.Title != "B [beta]" || b.URL != "https://b.example/x(1)" || strings.Join(b.Folder, "/") != "3 RESOURCES/Tech" ||
		strings.Join(b.Goals, ",") != "W-1,H-2" || b.Project != "projects/alpha" || len(b.Problems) != 1 || b.rest != "note" {
		t.Fatalf("%+v", b)
	}
	if !items[3].Pin || len(items[0].Folder) != 0 {
		t.Fatalf("%+v %+v", items[3], items[0])
	}
	if got := FormatBookmarkLine(b); got != `- [B \[beta\]](https://b.example/x\(1\)) [goal:: W-1, H-2] [project:: projects/alpha] [problem:: 2] note` {
		t.Fatal(got)
	}
}

func TestBookmarkLinkHref(t *testing.T) {
	for in, want := range map[string]string{"https://x.fr/a": "https://x.fr/a", "x.fr/a": "https://x.fr/a", "javascript:alert(1)": "", "a b": "", "": ""} {
		if got := LinkHref(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestInsertBookmarkCreatesMissingFolders(t *testing.T) {
	lines := strings.Split(bmSrc, "\n")
	lines, err := insertBookmark(lines, []string{"3 RESOURCES", "Design"}, "- [D](https://d.example)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(strings.Join(lines, "\n"), "* [C](https://c.example) [pin:: true]\n\n### Design\n\n- [D](https://d.example)\n") {
		t.Fatalf("%s", strings.Join(lines, "\n"))
	}
	lines, _ = insertBookmark(lines, []string{"0 INBOX"}, "- [E](https://e.example)")
	if !strings.Contains(strings.Join(lines, "\n"), "- [A](https://a.example)\n- [E](https://e.example)\n\n## 3 RESOURCES") {
		t.Fatalf("%s", strings.Join(lines, "\n"))
	}
}

func TestChangeBookmarkMoveKeepsFieldsAndRefusesStale(t *testing.T) {
	dir := gitBrain(t, map[string]string{BookmarksFile: bmSrc})
	b := New(dir, false)
	ctx := context.Background()
	if _, err := b.ChangeBookmark(ctx, BookmarkOp{Action: "move", N: 2, Item: "https://wrong.example", Folder: []string{"0 INBOX"}}); err != ErrStale {
		t.Fatalf("stale: %v", err)
	}
	if _, err := b.ChangeBookmark(ctx, BookmarkOp{Action: "move", N: 2, Item: "https://b.example/x(1)", Folder: []string{"0 INBOX"}}); err != nil {
		t.Fatal(err)
	}
	bm, _ := b.Bookmarks()
	got := bm.Items[2]
	if got.Title != "B [beta]" || strings.Join(got.Folder, "/") != "0 INBOX" || got.Project != "projects/alpha" || len(got.Goals) != 2 || len(got.Problems) != 1 {
		t.Fatalf("%+v", got)
	}
	if _, err := b.ChangeBookmark(ctx, BookmarkOp{Action: "add", URL: "javascript:x"}); err != ErrBadInput {
		t.Fatalf("bad url: %v", err)
	}
}

func gitBrain(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "-m", "init"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	return dir
}
