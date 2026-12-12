// Package draftsuggestions proposes a WhatsApp draft through the « Demander au brain » engine, under the same hourly
// limit and monthly cap. The draft is only kept: sending stays a separate click.
package draftsuggestions

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/asks"
	"app/handlers/writes"
	"app/services"
)

const system = "Tu rédiges un brouillon de réponse WhatsApp pour le propriétaire : en français, court, naturel, au ton de la " +
	"conversation. Réponds seulement par le texte du message, sans guillemets."

type StoreSuggestion struct {
	Chat string `json:"chat"`
}

func (f *StoreSuggestion) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Chat, rule.Required, rule.Max(128)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSuggestion]()
	if err != nil {
		return web.Fail(err)
	}
	s := services.From(r)
	refuse := func(msg string) *web.Response {
		inertia.Flash(r, "toast", writes.Toast{Error: msg})
		return web.Back()
	}
	switch {
	case s.WhatsApp == nil:
		return refuse("WhatsApp n'est pas lié sur cette instance.")
	case s.Ask == nil:
		return refuse("Demander au brain n'est pas branché sur cette instance.")
	}
	msgs, err := s.WhatsApp.Messages(r, form.Chat)
	if err != nil {
		return web.Fail(err)
	}
	if len(msgs) == 0 {
		return refuse("Cette conversation est vide.")
	}
	if msg := asks.Budget(r); msg != "" {
		return refuse(msg)
	}
	if len(msgs) > 20 {
		msgs = msgs[len(msgs)-20:]
	}
	var b strings.Builder
	for _, m := range msgs {
		who := "Eux"
		if m.FromMe {
			who = "Moi"
		}
		b.WriteString(who + " : " + m.Text + "\n")
	}
	reply, err := s.Ask.Complete(r, system, b.String())
	if err != nil {
		return refuse("Aucun moteur n'a pu répondre. Réessaie dans un moment.")
	}
	asks.Spend(r, reply.CostUSD)
	if err := s.WhatsApp.SaveDraft(r, form.Chat, strings.TrimSpace(reply.Text)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Brouillon proposé : relis-le avant d'envoyer."})
	return web.Back()
}
