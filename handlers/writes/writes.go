// Package writes turns the outcome of a brain write into what the page shows: a toast with « Annuler », or the
// reason in plain French.
package writes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
)

// Toast is the flashed message a page shows after a write. Undo is the commit « Annuler » reverts.
type Toast struct {
	Message string `json:"message,omitempty"`
	Undo    string `json:"undo,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Done flashes the outcome of a write and sends the browser back.
func Done(r *web.Request, c brain.Commit, err error, message string) *web.Response {
	if err != nil {
		if msg, ok := Reason(err); ok {
			inertia.Flash(r, "toast", Toast{Error: msg})
			return web.Back()
		}
		return web.Fail(err)
	}
	t := Toast{Message: message}
	if c.SHA != "" {
		t.Undo = c.SHA
	} else {
		t.Message = "Rien n'a changé."
	}
	inertia.Flash(r, "toast", t)
	return web.Back()
}

// Reason is the plain French reason of a refused write (false: an unexpected failure).
func Reason(err error) (string, bool) {
	switch {
	case errors.Is(err, brain.ErrEditedOutside):
		return "Ce fichier est en cours de modification ailleurs : réessaie dans un instant.", true
	case errors.Is(err, brain.ErrStale):
		return "La page n'était plus à jour : recharge et réessaie.", true
	case errors.Is(err, brain.ErrNotCockpit):
		return "Ce changement ne vient pas du cockpit : rien n'a été annulé.", true
	case errors.Is(err, brain.ErrCannotUndo):
		return "Impossible d'annuler : le fichier a changé depuis.", true
	case errors.Is(err, brain.ErrNotEnoughPoints):
		return "Pas assez de points pour cet échange.", true
	case errors.Is(err, brain.ErrInvalid), errors.Is(err, brain.ErrBadInput), errors.Is(err, brain.ErrNotFound):
		return "Cette demande n'est pas valide.", true
	}
	return "", false
}

// Ref is the line a todo write is about, as the page read it.
type Ref struct {
	ID   string `json:"id"`
	Hash string `json:"hash"`
}

func (f Ref) TodoRef() brain.TodoRef { return brain.TodoRef{ID: f.ID, Hash: f.Hash} }
