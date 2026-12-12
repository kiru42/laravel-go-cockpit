// Package drafts keeps a WhatsApp draft. Nothing is sent.
package drafts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/writes"
	"app/services"
)

type StoreDraft struct {
	Chat string `json:"chat"`
	Text string `json:"text"`
}

func (f *StoreDraft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Chat, rule.Required, rule.Max(128)),
		rule.Field(&f.Text, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreDraft]()
	if err != nil {
		return web.Fail(err)
	}
	in := services.From(r).WhatsApp
	if in == nil {
		inertia.Flash(r, "toast", writes.Toast{Error: "WhatsApp n'est pas lié sur cette instance."})
		return web.Back()
	}
	if err := in.SaveDraft(r, form.Chat, form.Text); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Brouillon gardé."})
	return web.Back()
}
