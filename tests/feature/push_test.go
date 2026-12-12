package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/commands"
	"app/push"
	"app/services"
)

var sub = url.Values{"endpoint": {"https://push.example.com/abc"}, "p256dh": {"key"}, "auth": {"secret"}}

func TestNotificationsAreTurnedOnAndOffFromTheSettings(t *testing.T) {
	client := onMonday(t)
	client.Get("/settings").AssertOK().AssertInertia("Settings/Index").AssertProp("subscriptions", 0).AssertProp("calendar", "")

	client.From("/settings").Post("/push/subscriptions", sub).
		AssertFlash("toast.message", "Notifications activées sur cet appareil.").
		AssertProp("subscriptions", 1)
	client.From("/settings").Post("/push/subscriptions", sub).AssertProp("subscriptions", 1)

	client.From("/settings").DeleteJSON("/push/subscriptions", map[string]string{"endpoint": sub.Get("endpoint")})
	client.Get("/settings").AssertProp("subscriptions", 0)
}

func TestTheEveningRecapGoesToEverySubscribedBrowser(t *testing.T) {
	client := tests_at(t, time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)) // 21:00 in Paris
	client.From("/settings").Post("/push/subscriptions", sub)

	client.Command("notify:recap").AssertSuccessful()
	fake := services.From(client.Context()).Push.(*push.Fake)
	if len(fake.Sent) != 1 || fake.Sent[0].Title != "🌙 Récap du soir" || !strings.HasPrefix(fake.Sent[0].Body, "🔁 Encore : Daily standup") {
		t.Fatalf("%+v", fake.Sent)
	}
	if ok, _ := commands.AtParis(21)(client.Context()); !ok {
		t.Fatal("20:00 UTC in December is 21:00 in Paris")
	}

	fake.Gone = map[string]bool{sub.Get("endpoint"): true}
	client.Command("notify:recap").AssertSuccessful()
	client.Get("/settings").AssertProp("subscriptions", 0)
}

func TestTheAgendaCountsInTheLoadOnlyWhenOneIsPluggedIn(t *testing.T) {
	onMonday(t).Get("/today").AssertProp("load.busy", 0)
	onMonday(t, laraveltest.Env(map[string]string{"CALENDAR": "fixed"})).Get("/today").
		AssertProp("load.busy", 60).
		AssertProp("load.phrase", "1h prévues · 30 min en retard · 1h d'agenda · 6h libres · reste 3h30")
}

func tests_at(t *testing.T, at time.Time) *laraveltest.Client {
	client := onMonday(t)
	client.TravelTo(at)
	return client
}
