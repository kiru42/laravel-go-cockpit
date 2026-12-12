package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"app/brain/braintest"
)

func TestFavorisShowPinnedFirstThenFolders(t *testing.T) {
	onMonday(t).Get("/bookmarks").
		AssertOK().
		AssertInertia("Bookmarks/Index").
		AssertProp("pinned.0.title", "Pinned tool").
		AssertProp("groups.0.path.0", "0 INBOX").
		AssertProp("groups.0.items.0.title", "Example news").
		AssertProp("groups.2.path.1", "Tech").
		AssertProp("groups.2.items.0.site", "go.example.dev").
		AssertDontSee("Une note en prose")
}

func TestAFavoriIsAddedToTheInboxThenMovedKeepingItsFieldsWithAnnuler(t *testing.T) {
	client, dir := writable(t)
	f := "resources/bookmarks/Bookmarks.md"

	client.From("/bookmarks").Post("/bookmarks", url.Values{"action": {"add"}, "url": {"new.example.com/page"}, "title": {"New page"}}).
		AssertFlash("toast.message", "Favoris mis à jour : New page").
		AssertProp("groups.0.items.1.url", "https://new.example.com/page")
	res := client.From("/bookmarks").Post("/bookmarks", url.Values{"action": {"move"}, "n": {"2"}, "item": {"https://go.example.dev"}, "folder": {"0 INBOX"}})
	got := braintest.Read(t, dir, f)
	if !strings.Contains(got, "## 0 INBOX\n\n- [Example news](https://news.example.com)\n- [New page](https://new.example.com/page)\n- [Go docs](https://go.example.dev) [goal:: W-1] [project:: projects/alpha] [problem:: 2]\n\n## 3 RESOURCES") {
		t.Fatalf("file:\n%s", got)
	}
	head := braintest.Git(t, dir, "rev-parse", "HEAD")
	res.AssertFlash("toast.undo", head)
	client.From("/bookmarks").Post("/undo", url.Values{"sha": {head}}).AssertProp("groups.2.items.0.title", "Go docs")

	client.From("/bookmarks").Post("/bookmarks", url.Values{"action": {"move"}, "n": {"0"}, "item": {"https://stale.example"}, "folder": {"0 INBOX"}}).
		AssertFlash("toast.error", "La page n'était plus à jour : recharge et réessaie.")
}
