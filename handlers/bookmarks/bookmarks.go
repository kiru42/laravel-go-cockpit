// Package bookmarks is « Favoris »: the links of Bookmarks.md, pinned first, then by folder; add, move, pin, archive,
// delete, one commit each, with « Annuler ».
package bookmarks

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type group struct {
	Path  []string         `json:"path"`
	Items []brain.Bookmark `json:"items"`
}

// Index lists the pinned links, then every folder with its own links (folders with none included, to move into).
func Index(r *web.Request) *web.Response {
	bm, err := services.From(r).Brain.Bookmarks()
	if err != nil {
		return web.Fail(err)
	}
	pinned := []brain.Bookmark{}
	groups := []group{}
	at := map[string]int{}
	add := func(p []string) int {
		k := strings.Join(p, "\x00")
		if i, ok := at[k]; ok {
			return i
		}
		at[k] = len(groups)
		groups = append(groups, group{Path: p, Items: []brain.Bookmark{}})
		return at[k]
	}
	for _, b := range bm.Items {
		if len(b.Folder) == 0 {
			add(b.Folder)
		}
	}
	for _, f := range bm.Folders {
		add(f.Path)
	}
	for _, b := range bm.Items {
		if b.Pin {
			pinned = append(pinned, b)
		}
		i := add(b.Folder)
		groups[i].Items = append(groups[i].Items, b)
	}
	return inertia.Render("Bookmarks/Index", inertia.Props{"pinned": pinned, "groups": groups})
}

type StoreBookmark struct {
	Action string `json:"action"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Folder string `json:"folder"` // the folder's names joined by a line break
	N      int    `json:"n"`
	Item   string `json:"item"`
}

func (f *StoreBookmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In("add", "move", "pin", "archive", "delete")),
		rule.Field(&f.URL, rule.Max(2048)),
		rule.Field(&f.Title, rule.Max(300)),
		rule.Field(&f.Folder, rule.Max(600)),
		rule.Field(&f.Item, rule.Max(2048)),
	)
}

// Store applies one change to Bookmarks.md.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreBookmark]()
	if err != nil {
		return web.Fail(err)
	}
	var folder []string
	if strings.TrimSpace(form.Folder) != "" {
		folder = strings.Split(form.Folder, "\n")
	}
	op := brain.BookmarkOp{Action: form.Action, URL: form.URL, Title: form.Title, Folder: folder, N: form.N, Item: form.Item}
	c, err := services.From(r).Brain.ChangeBookmark(r, op)
	what := form.Title
	if what == "" {
		what = brain.Site(form.Item)
		if form.Action == "add" {
			what = brain.Site(brain.LinkHref(form.URL))
		}
	}
	return writes.Done(r, c, err, "Favoris mis à jour : "+what)
}
