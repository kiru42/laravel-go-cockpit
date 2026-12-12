package settings

import (
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/push"
	"app/services"
)

// Index is « Réglages »: notifications (this instance's own keys) and whether an agenda is plugged in.
func Index(r *web.Request) *web.Response {
	s := services.From(r)
	publicKey := ""
	if s.Push == nil {
		k, err := push.LoadKeys(s.PushKeysFile)
		if err != nil {
			return web.Fail(err)
		}
		publicKey = k.Public
	} else {
		publicKey = "test-key"
	}
	n, err := model.Query[models.PushSubscription]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	calendar := ""
	if s.Calendar != nil {
		calendar = s.Calendar.Name()
	}
	return inertia.Render("Settings/Index", inertia.Props{
		"vapidKey":      publicKey,
		"subscriptions": n,
		"calendar":      calendar,
	})
}

type UpdateLanguage struct {
	Lang string `json:"lang"`
}

func (f *UpdateLanguage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Lang, rule.Required, rule.In("fr", "en")))
}

// Language keeps the language for a year in a cookie; the page reloads in it.
func Language(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateLanguage]()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Location("/settings").WithCookie(cookie.New("lang", form.Lang, 365*24*time.Hour))
}
