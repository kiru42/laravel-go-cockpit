// Package chats is the WhatsApp inbox: the conversations, one chat's messages and its draft. Read only: nothing is
// ever sent from here.
package chats

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
	"app/whatsapp"
)

type status struct {
	State string `json:"state"` // disabled, offline, connected
	Label string `json:"label"`
}

// Status is the connector's state in plain French.
func Status(in *whatsapp.Inbox) status {
	switch {
	case in == nil:
		return status{"disabled", "Non lié — liaison à faire par le propriétaire"}
	case !in.Connected():
		return status{"offline", "Non connecté : aucun appareil lié ou WhatsApp injoignable"}
	}
	return status{"connected", "Connecté"}
}

type ChatQuery struct {
	Chat string `json:"chat"`
}

func Index(r *web.Request) *web.Response {
	s := services.From(r)
	in := s.WhatsApp
	props := inertia.Props{
		"status":    Status(in),
		"autoReply": false,
		"canDraft":  s.Ask != nil,
		"chats":     []whatsapp.Chat{},
		"chat":      "",
		"messages":  []whatsapp.Message{},
		"draft":     "",
	}
	if in == nil {
		return inertia.Render("WhatsApp/Index", props)
	}
	chats, err := in.Chats(r)
	if err != nil {
		return web.Fail(err)
	}
	props["chats"] = chats
	q, err := r.Query[ChatQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if chat := q.Chat; chat != "" {
		msgs, err := in.Messages(r, chat)
		if err != nil {
			return web.Fail(err)
		}
		draft, err := in.Draft(r, chat)
		if err != nil {
			return web.Fail(err)
		}
		props["chat"], props["messages"], props["draft"] = chat, msgs, draft
	}
	return inertia.Render("WhatsApp/Index", props)
}
