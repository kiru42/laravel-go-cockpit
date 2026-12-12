package postponements

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StorePostponement struct {
	writes.Ref
	Day string `json:"day"`
}

func (f *StorePostponement) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.Max(1024)),
		rule.Field(&f.Hash, rule.Required, rule.Max(40)),
		rule.Field(&f.Day, rule.Required, rule.Max(10)),
	)
}

// Store moves a todo to a later day (« Reporter à… »).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePostponement]()
	if err != nil {
		return web.Fail(err)
	}
	b := services.From(r).Brain
	today := brain.Today(date.Now(r))
	text := b.TodoText(form.Ref.TodoRef())
	c, err := b.Postpone(r, form.Ref.TodoRef(), form.Day, today)
	return writes.Done(r, c, err, "Reportée au "+brain.DueLabel(form.Day, today)+" : "+text)
}
