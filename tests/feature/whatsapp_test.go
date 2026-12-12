package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
)

const alice = "10000000001@s.whatsapp.net"

func TestWhatsAppIsDisabledAndSaysItIsNotLinked(t *testing.T) {
	client := onMonday(t)
	client.Get("/whatsapp").
		AssertOK().
		AssertInertia("WhatsApp/Index").
		AssertProp("status.state", "disabled").
		AssertProp("status.label", "Non lié — liaison à faire par le propriétaire").
		AssertProp("autoReply", false)
	client.From("/whatsapp").Post("/whatsapp/messages", url.Values{"chat": {alice}, "text": {"Bonjour"}}).
		AssertFlash("toast.error", "WhatsApp n'est pas lié sur cette instance : rien n'est parti.")
}

func TestWhatsAppWithTheFakeClientDraftsThenSendsOnlyOnClick(t *testing.T) {
	client := onMonday(t, laraveltest.Env(map[string]string{
		"WHATSAPP_CLIENT": "fake",
		"WHATSAPP_DIR":    t.TempDir() + "/whatsapp",
		"ASK_ENGINE":      "fake",
		"ASK_FAKE_TEXT":   "Avec plaisir, à demain !",
	}))
	client.Get("/whatsapp").
		AssertOK().
		AssertProp("status.state", "connected").
		AssertProp("chats.0.name", "Alice Exemple")
	client.Get("/whatsapp?chat="+url.QueryEscape(alice)).
		AssertProp("messages.0.text", "Salut ! On se voit demain ?").
		AssertProp("messages.0.fromMe", false)

	client.From("/whatsapp?chat="+url.QueryEscape(alice)).Post("/whatsapp/drafts/suggestions", url.Values{"chat": {alice}}).
		AssertFlash("toast.message", "Brouillon proposé : relis-le avant d'envoyer.").
		AssertProp("draft", "Avec plaisir, à demain !").
		AssertPropMissing("messages.1")

	client.From("/whatsapp?chat="+url.QueryEscape(alice)).Post("/whatsapp/drafts", url.Values{"chat": {alice}, "text": {"Avec plaisir !"}}).
		AssertProp("draft", "Avec plaisir !")

	client.From("/whatsapp?chat="+url.QueryEscape(alice)).Post("/whatsapp/messages", url.Values{"chat": {alice}, "text": {"Avec plaisir !"}}).
		AssertFlash("toast.message", "Message envoyé.").
		AssertProp("messages.1.text", "Avec plaisir !").
		AssertProp("messages.1.fromMe", true).
		AssertProp("draft", "")
}
