// Package review is « Revue »: the backlog to sort out and the brain lines to fix.
package review

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	rv, err := services.From(r).Brain.Review(r, brain.Today(date.Now(r)))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Review/Index", inertia.Props{"triage": rv.Triage, "issues": rv.Issues})
}
