package completions

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StoreCompletion struct {
	writes.Ref
}

func (f *StoreCompletion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.Max(1024)),
		rule.Field(&f.Hash, rule.Required, rule.Max(40)),
	)
}

// Store ticks a todo: done today.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCompletion]()
	if err != nil {
		return web.Fail(err)
	}
	b := services.From(r).Brain
	text := b.TodoText(form.Ref.TodoRef())
	c, err := b.Tick(r, form.Ref.TodoRef(), brain.Today(date.Now(r)))
	return writes.Done(r, c, err, "Fait : "+text)
}
