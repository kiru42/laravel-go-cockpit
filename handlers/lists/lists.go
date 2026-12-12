package lists

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

// Index is « Listes »: every never-ending list of the brain.
func Index(r *web.Request) *web.Response {
	all, err := services.From(r).Brain.Lists()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Lists/Index", inertia.Props{"lists": all})
}
