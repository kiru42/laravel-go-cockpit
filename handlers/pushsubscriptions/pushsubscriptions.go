package pushsubscriptions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brain"
	"app/commands"
	"app/handlers/writes"
	"app/models"
)

type StoreSubscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

func (f *StoreSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.Max(2048), rule.StartsWith("https://")),
		rule.Field(&f.P256dh, rule.Required, rule.Max(200)),
		rule.Field(&f.Auth, rule.Required, rule.Max(100)),
	)
}

// Store turns notifications on for this browser (its subscription replaces an older one of the same endpoint).
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSubscription]()
	if err != nil {
		return web.Fail(err)
	}
	hash := commands.EndpointHash(form.Endpoint)
	if _, err := model.Query[models.PushSubscription]().WhereEq("endpoint_hash", hash).Delete(r); err != nil {
		return web.Fail(err)
	}
	sub := models.PushSubscription{Endpoint: form.Endpoint, EndpointHash: hash, P256dh: form.P256dh, Auth: form.Auth}
	if err := model.Create(r, &sub); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Notifications activées sur cet appareil."})
	return web.Back()
}

type DestroySubscription struct {
	Endpoint string `json:"endpoint"`
}

func (f *DestroySubscription) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Endpoint, rule.Required, rule.Max(2048)))
}

// Destroy turns them off for this browser.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[DestroySubscription]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.PushSubscription]().WhereEq("endpoint_hash", commands.EndpointHash(form.Endpoint)).Delete(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Notifications désactivées sur cet appareil."})
	return web.Back()
}

// Test sends a test push to every subscribed device, on a click only.
func Test(r *web.Request) *web.Response {
	n, err := commands.SendAll(r, brain.Push{Title: "Cockpit Go", Body: "Notification de test.", URL: "/settings", Tag: "test"})
	if err != nil && n == 0 {
		inertia.Flash(r, "toast", writes.Toast{Error: "La notification de test n'est pas partie."})
		return web.Back()
	}
	inertia.Flash(r, "toast", writes.Toast{Message: "Notification de test envoyée."})
	return web.Back()
}
