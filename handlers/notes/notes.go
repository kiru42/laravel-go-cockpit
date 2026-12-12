package notes

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type NoteQuery struct {
	Path string `json:"path"`
}

func (q *NoteQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Path, rule.Required, rule.Max(1024)))
}

type crumb struct {
	Label string `json:"label"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[NoteQuery]()
	if err != nil {
		return web.Fail(err)
	}
	note, err := services.From(r).Brain.Note(q.Path)
	if errors.Is(err, brain.ErrNotFound) || errors.Is(err, brain.ErrInvalid) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	crumbs := []crumb{}
	parts := strings.Split(note.Path, "/")
	for _, p := range parts[:len(parts)-1] {
		crumbs = append(crumbs, crumb{Label: p})
	}

	return inertia.Render("Notes/Show", inertia.Props{
		"path":   note.Path,
		"title":  note.Title,
		"html":   note.HTML,
		"crumbs": crumbs,
	})
}
