package today

import (
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type next struct {
	Todo brain.Todo `json:"todo"`
	Why  []string   `json:"why"`
}

// Index is « Aujourd'hui »: today's load against the free time, the next task, the 7 next days, what is due now.
func Index(r *web.Request) *web.Response {
	today := brain.Today(date.Now(r))
	p, err := services.From(r).Planner(r, today)
	if err != nil {
		return web.Fail(err)
	}

	week := make([]brain.Load, 7)
	for i := range week {
		week[i] = p.Day(today.AddDays(i))
		week[i].Items, week[i].RoutineItems = nil, nil
	}
	dueNow, focus := []brain.Todo{}, []brain.Todo{}
	for _, t := range p.Todos {
		_, end, dated := brain.Period(t.Due)
		switch {
		case t.Doing:
			focus = append(focus, t)
		case dated && end.Before(today), t.Due == today.String(), t.Plan != "" && t.Plan <= today.String():
			t.DueLabel = brain.DueLabel(t.Due, today)
			dueNow = append(dueNow, t)
		}
	}
	sort.SliceStable(dueNow, func(i, j int) bool {
		a, _ := brain.Score(dueNow[i], today)
		b, _ := brain.Score(dueNow[j], today)
		return a > b
	})

	props := inertia.Props{
		"today":  today.String(),
		"load":   p.Day(today),
		"week":   week,
		"dueNow": dueNow,
		"focus":  focus,
		"next":   nil,
		"moves":  brain.Moves(today),
	}
	if t, why, ok := p.Next(); ok {
		t.DueLabel = brain.DueLabel(t.Due, today)
		props["next"] = next{Todo: t, Why: why}
	}
	return inertia.Render("Today/Index", props)
}
