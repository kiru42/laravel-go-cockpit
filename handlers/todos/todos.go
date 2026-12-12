package todos

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	b := services.From(r).Brain
	todos, err := b.Todos()
	if err != nil {
		return web.Fail(err)
	}
	folders, err := b.Folders()
	if err != nil {
		return web.Fail(err)
	}
	today := brain.Today(date.Now(r))
	agenda := brain.Plan(todos, today)

	return inertia.Render("Todos/Index", inertia.Props{
		"today":      today.String(),
		"overdue":    orEmpty(agenda.Overdue),
		"todayTodos": orEmpty(agenda.Today),
		"upcoming":   orEmpty(agenda.Upcoming),
		"undated":    agenda.Undated,
		"folders":    folders,
		"moves":      brain.Moves(today),
	})
}

func orEmpty(ts []brain.Todo) []brain.Todo {
	if ts == nil {
		return []brain.Todo{}
	}
	return ts
}
