package checkins

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StoreCheckin struct {
	writes.Ref
	Done bool `json:"done"`
}

func (f *StoreCheckin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.Max(1024)),
		rule.Field(&f.Hash, rule.Required, rule.Max(40)),
	)
}

// Store validates a routine for today, or takes the validation back.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCheckin]()
	if err != nil {
		return web.Fail(err)
	}
	b := services.From(r).Brain
	text := b.TodoText(form.Ref.TodoRef())
	c, err := b.CheckIn(r, form.Ref.TodoRef(), brain.Today(date.Now(r)), form.Done)
	msg := "Validée : " + text
	if !form.Done {
		msg = "Plus validée aujourd'hui : " + text
	}
	return writes.Done(r, c, err, msg)
}
