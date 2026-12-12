package goals

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

type pillar struct {
	Name  string       `json:"name"`
	Goals []brain.Goal `json:"goals"`
}

// Index is « Objectifs »: each pillar's goals with their progress and whether they are behind their plan.
func Index(r *web.Request) *web.Response {
	today := brain.Today(date.Now(r))
	all, err := services.From(r).Brain.Goals(today)
	if err != nil {
		return web.Fail(err)
	}
	pillars := []pillar{}
	for _, g := range all {
		if len(pillars) == 0 || pillars[len(pillars)-1].Name != g.Pillar {
			pillars = append(pillars, pillar{Name: g.Pillar})
		}
		pillars[len(pillars)-1].Goals = append(pillars[len(pillars)-1].Goals, g)
	}
	return inertia.Render("Goals/Index", inertia.Props{"today": today.String(), "pillars": pillars})
}
