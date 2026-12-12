package undos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/writes"
	"app/services"
)

type StoreUndo struct {
	SHA string `json:"sha"`
}

func (f *StoreUndo) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SHA, rule.Required, rule.Max(40)))
}

// Store reverts one cockpit commit (« Annuler »).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreUndo]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = services.From(r).Brain.Undo(r, form.SHA)
	if msg, ok := writes.Reason(err); ok {
		inertia.Flash(r, "toast", writes.Toast{Error: msg})
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Annulé."})
	return web.Back()
}
