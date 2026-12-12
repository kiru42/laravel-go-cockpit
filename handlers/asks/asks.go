// Package asks is « Demander au brain »: a question, an answer from the brain's notes, each source cited. Read only.
package asks

import (
	"errors"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/ask"
	"app/handlers/writes"
	"app/services"
)

// spent is the month's paid spend in micro-dollars, in the cache (database store in production).
func spentKey(r *web.Request) string { return "ask:spend:" + date.Now(r).Format("2006-01") }

func spent(r *web.Request) float64 {
	v, _, _ := cache.Get[int64](r, spentKey(r))
	return float64(v) / 1e6
}

// Budget takes one call from the hourly limit and checks the month's cap; it returns the plain reason of a refusal
// ("" when the call may go). Shared by every use of the engine (questions, WhatsApp drafts).
func Budget(r *web.Request) string {
	s := services.From(r)
	if _, err := rate.Attempt(r, "ask", rate.PerHour(s.AskPerHr)); err != nil {
		return fmt.Sprintf("Tu as déjà posé %d questions dans l'heure : réessaie un peu plus tard.", s.AskPerHr)
	}
	if spent(r) >= s.AskCapUSD {
		return "Plafond du mois atteint : plus de question payante avant le mois prochain."
	}
	return ""
}

// Spend adds an engine call's cost to the month's spend.
func Spend(r *web.Request, costUSD float64) {
	if costUSD > 0 {
		_, _ = cache.IncrementOrAdd(r, spentKey(r), int64(costUSD*1e6+0.5), 40*24*time.Hour)
	}
}

// Index shows the question box, whether an engine is set up, and the month's spend against the cap.
func Index(r *web.Request) *web.Response {
	s := services.From(r)
	return inertia.Render("Ask/Index", inertia.Props{
		"configured": s.Ask != nil,
		"capUsd":     s.AskCapUSD,
		"spentUsd":   spent(r),
		"perHour":    s.AskPerHr,
	})
}

type StoreQuestion struct {
	Question string `json:"question"`
}

func (f *StoreQuestion) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Question, rule.Required, rule.Min(3), rule.Max(500)))
}

// Store asks the brain. Past the hourly limit or the month's cap it refuses with a plain reason; it never writes.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreQuestion]()
	if err != nil {
		return web.Fail(err)
	}
	s := services.From(r)
	refuse := func(msg string) *web.Response {
		inertia.Flash(r, "toast", writes.Toast{Error: msg})
		return web.Back()
	}
	if s.Ask == nil {
		return refuse("Demander au brain n'est pas branché sur cette instance.")
	}
	if msg := Budget(r); msg != "" {
		return refuse(msg)
	}
	lib, err := s.Brain.Library()
	if err != nil {
		return web.Fail(err)
	}
	a, err := ask.Ask(r, s.Ask, lib, form.Question)
	if errors.Is(err, ask.ErrNotConfigured) {
		return refuse("Demander au brain n'est pas branché sur cette instance.")
	}
	if err != nil {
		return refuse("Aucun moteur n'a pu répondre. Réessaie dans un moment.")
	}
	Spend(r, a.CostUSD)
	inertia.Flash(r, "answer", map[string]any{"question": form.Question, "answer": a})
	return web.Back()
}
