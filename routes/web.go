package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/asks"
	"app/handlers/bookmarks"
	"app/handlers/brainview"
	"app/handlers/chats"
	"app/handlers/checkins"
	"app/handlers/completions"
	"app/handlers/drafts"
	"app/handlers/draftsuggestions"
	"app/handlers/folders"
	"app/handlers/goals"
	"app/handlers/listitems"
	"app/handlers/lists"
	"app/handlers/notes"
	"app/handlers/outgoing"
	"app/handlers/postponements"
	"app/handlers/pushsubscriptions"
	"app/handlers/redemptions"
	"app/handlers/review"
	"app/handlers/rewards"
	"app/handlers/routines"
	"app/handlers/settings"
	"app/handlers/today"
	"app/handlers/todos"
	"app/handlers/undos"
	"app/handlers/week"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todos.Index)
	route.Get("/folders", folders.Index)
	route.Get("/notes", notes.Show)
	route.Get("/brain", brainview.Home)
	route.Get("/brain/tree", brainview.Tree)
	route.Get("/brain/search", brainview.Search)
	route.Get("/brain/map", brainview.Map)
	route.Get("/ask", asks.Index)
	route.Post("/ask", asks.Store)
	route.Post("/todos", todos.Store)
	route.Put("/todos", todos.Update)
	route.Post("/completions", completions.Store)
	route.Post("/postponements", postponements.Store)
	route.Get("/today", today.Index)
	route.Get("/week", week.Index)
	route.Get("/routines", routines.Index)
	route.Post("/checkins", checkins.Store)
	route.Get("/goals", goals.Index)
	route.Get("/rewards", rewards.Index)
	route.Post("/rewards/redemptions", redemptions.Store)
	route.Get("/review", review.Index)
	route.Get("/bookmarks", bookmarks.Index)
	route.Post("/bookmarks", bookmarks.Store)
	route.Get("/lists", lists.Index)
	route.Post("/lists/items", listitems.Store)
	route.Get("/whatsapp", chats.Index)
	route.Post("/whatsapp/drafts", drafts.Store)
	route.Post("/whatsapp/drafts/suggestions", draftsuggestions.Store)
	route.Post("/whatsapp/messages", outgoing.Store)
	route.Get("/settings", settings.Index)
	route.Post("/settings/language", settings.Language)
	route.Post("/push/subscriptions", pushsubscriptions.Store)
	route.Delete("/push/subscriptions", pushsubscriptions.Destroy)
	route.Post("/push/test", pushsubscriptions.Test)
	route.Post("/undo", undos.Store)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
