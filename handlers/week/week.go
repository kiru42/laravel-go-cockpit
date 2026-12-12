package week

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type PlannerQuery struct {
	Zoom  string `json:"zoom"`
	Start string `json:"start"`
}

// Index is the planner: the load and the content of each day, zoomed on a day, 3 days, a week or a month.
func Index(r *web.Request) *web.Response {
	q, err := r.Query[PlannerQuery]()
	if err != nil {
		return web.Fail(err)
	}
	today := brain.Today(date.Now(r))
	start, ok := brain.ValidDay(q.Start)
	if !ok {
		start = today
	}

	var first date.Date
	var n int
	var prev, next date.Date
	switch q.Zoom {
	case "day":
		first, n, prev, next = start, 1, start.AddDays(-1), start.AddDays(1)
	case "3days":
		first, n, prev, next = start, 3, start.AddDays(-3), start.AddDays(3)
	case "month":
		first = date.Date{Year: start.Year, Month: start.Month, Day: 1}
		n = first.DaysUntil(first.AddMonths(1))
		prev, next = first.AddMonths(-1), first.AddMonths(1)
	default:
		q.Zoom = "week"
		first = start.AddDays(-((int(start.Weekday()) + 6) % 7))
		n, prev, next = 7, first.AddDays(-7), first.AddDays(7)
	}

	p, err := services.From(r).Planner(r, today)
	if err != nil {
		return web.Fail(err)
	}
	days := make([]brain.Load, n)
	for i := range days {
		days[i] = p.Day(first.AddDays(i))
		for j := range days[i].Items {
			days[i].Items[j].DueLabel = brain.DueLabel(days[i].Items[j].Due, today)
		}
		if q.Zoom == "month" {
			days[i].Items, days[i].RoutineItems = nil, nil
		}
	}

	return inertia.Render("Week/Index", inertia.Props{
		"today": today.String(),
		"zoom":  q.Zoom,
		"start": first.String(),
		"prev":  prev.String(),
		"next":  next.String(),
		"lead":  (int(first.Weekday()) + 6) % 7,
		"days":  days,
	})
}
