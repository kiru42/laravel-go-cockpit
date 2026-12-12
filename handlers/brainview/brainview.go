// Package brainview is the Brain view: home, tree, search and map, read only.
package brainview

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type top struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Hint  string `json:"hint"`
	Count int    `json:"count"`
}

// Home is « Par où commencer », the top folders and the brain's health.
func Home(r *web.Request) *web.Response {
	lib, err := services.From(r).Brain.Library()
	if err != nil {
		return web.Fail(err)
	}
	tops := []top{}
	for _, f := range lib.Tree().Folders {
		if f.Hint != "" {
			tops = append(tops, top{Path: f.Path, Label: f.Label, Hint: f.Hint, Count: f.Count})
		}
	}
	health := lib.Health()
	return inertia.Render("Brain/Home", inertia.Props{
		"start":  lib.Start(),
		"tops":   tops,
		"health": health,
		"counts": lib.Counts(),
	})
}

// Tree is every visible folder and note.
func Tree(r *web.Request) *web.Response {
	lib, err := services.From(r).Brain.Library()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Brain/Tree", inertia.Props{"tree": lib.Tree()})
}

type SearchQuery struct {
	Q     string `json:"q"`
	Scope string `json:"scope"`
}

// Search finds notes by title or text, filtered by Livres, Sources, Projets, Domaines.
func Search(r *web.Request) *web.Response {
	q, err := r.Query[SearchQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(brain.Scopes, q.Scope) {
		q.Scope = "all"
	}
	if len(q.Q) > 200 {
		q.Q = q.Q[:200]
	}
	lib, err := services.From(r).Brain.Library()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Brain/Search", inertia.Props{
		"q":      q.Q,
		"scope":  q.Scope,
		"hits":   lib.Search(q.Q, q.Scope, 60),
		"counts": lib.Counts(),
	})
}

type MapQuery struct {
	Private string `json:"private"`
}

// Map draws the notes and their links; `?private=hide` leaves the private parts off.
func Map(r *web.Request) *web.Response {
	q, err := r.Query[MapQuery]()
	if err != nil {
		return web.Fail(err)
	}
	b := services.From(r).Brain
	lib, err := b.Library()
	if err != nil {
		return web.Fail(err)
	}
	hide := q.Private == "hide"
	return inertia.Render("Brain/Map", inertia.Props{
		"map":         lib.Map(hide),
		"hidePrivate": hide,
		"canShow":     b.ShowPrivate,
	})
}
