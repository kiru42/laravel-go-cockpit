package todos

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StoreTodo struct {
	Folder string `json:"folder"`
	Text   string `json:"text"`
	Due    string `json:"due"`
	Est    string `json:"est"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Folder, rule.Required, rule.Max(512)),
		rule.Field(&f.Text, rule.Required, rule.Max(500)),
		rule.Field(&f.Due, rule.Max(10)),
		rule.Field(&f.Est, rule.Max(10)),
	)
}

// Store adds a todo to an area or project (« Nouvelle todo »).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := services.From(r).Brain.AddTodo(r, brain.NewTodo{Folder: form.Folder, Text: form.Text, Due: form.Due, Est: form.Est})
	return writes.Done(r, c, err, "Ajoutée : "+form.Text)
}

type UpdateTodo struct {
	writes.Ref
	Text string `json:"text"`
	Due  string `json:"due"`
	Est  string `json:"est"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ID, rule.Required, rule.Max(1024)),
		rule.Field(&f.Hash, rule.Required, rule.Max(40)),
		rule.Field(&f.Text, rule.Required, rule.Max(500)),
		rule.Field(&f.Due, rule.Max(10)),
		rule.Field(&f.Est, rule.Max(10)),
	)
}

// Update rewrites a todo's text, due and estimate (« Modifier »).
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateTodo]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := services.From(r).Brain.EditTodo(r, form.Ref.TodoRef(), brain.TodoEdit{Text: form.Text, Due: form.Due, Est: form.Est})
	return writes.Done(r, c, err, "Modifiée : "+form.Text)
}
