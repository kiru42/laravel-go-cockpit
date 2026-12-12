// Package outgoing sends a WhatsApp message: only from the owner's click on « Envoyer », never automatically.
package outgoing

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/writes"
	"app/services"
)

type StoreMessage struct {
	Chat string `json:"chat"`
	Text string `json:"text"`
}

func (f *StoreMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Chat, rule.Required, rule.Max(128)),
		rule.Field(&f.Text, rule.Required, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreMessage]()
	if err != nil {
		return web.Fail(err)
	}
	in := services.From(r).WhatsApp
	if in == nil {
		inertia.Flash(r, "toast", writes.Toast{Error: "WhatsApp n'est pas lié sur cette instance : rien n'est parti."})
		return web.Back()
	}
	if _, err := in.Send(r, form.Chat, form.Text); err != nil {
		inertia.Flash(r, "toast", writes.Toast{Error: "Le message n'est pas parti : WhatsApp n'est pas connecté."})
		return web.Back()
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Message envoyé."})
	return web.Back()
}
