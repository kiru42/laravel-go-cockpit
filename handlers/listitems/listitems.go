package listitems

import (
	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/handlers/writes"
	"app/services"
)

type StoreListItem struct {
	File   string `json:"file"`
	Action string `json:"action"`
	Text   string `json:"text"`
	N      int    `json:"n"`
	To     int    `json:"to"`
	Item   string `json:"item"`
}

func (f *StoreListItem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Max(512)),
		rule.Field(&f.Action, rule.Required, rule.In("add", "toggle", "move")),
		rule.Field(&f.Text, rule.Max(200)),
		rule.Field(&f.Item, rule.Max(400)),
	)
}

// Store adds, ticks or moves a list item, one commit, with « Annuler ».
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreListItem]()
	if err != nil {
		return web.Fail(err)
	}
	op := brain.ListOp{Action: form.Action, Text: form.Text, N: form.N, To: form.To, Item: form.Item}
	c, err := services.From(r).Brain.ChangeList(r, form.File, op, brain.Today(date.Now(r)))
	what := form.Item
	if form.Action == "add" {
		what = form.Text
	}
	return writes.Done(r, c, err, "Liste mise à jour : "+what)
}
