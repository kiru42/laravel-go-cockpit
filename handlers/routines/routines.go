package routines

import (
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

var partLabels = map[string]string{
	"morning":   "Matin",
	"afternoon": "Après-midi",
	"evening":   "Soir",
	"anytime":   "N'importe quand",
}

type group struct {
	Part     string          `json:"part"`
	Label    string          `json:"label"`
	Routines []brain.Routine `json:"routines"`
}

// Index shows today's routines by part of the day, and the ones not due today.
func Index(r *web.Request) *web.Response {
	today := brain.Today(date.Now(r))
	all, err := services.From(r).Brain.Routines(today)
	if err != nil {
		return web.Fail(err)
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Name < all[j].Name })

	groups := make([]group, len(brain.Parts))
	for i, p := range brain.Parts {
		groups[i] = group{Part: p, Label: partLabels[p], Routines: []brain.Routine{}}
	}
	later := []brain.Routine{}
	for _, rt := range all {
		if !rt.DueToday && !rt.DoneToday {
			later = append(later, rt)
			continue
		}
		for i, p := range brain.Parts {
			if rt.Part == p {
				groups[i].Routines = append(groups[i].Routines, rt)
			}
		}
	}

	return inertia.Render("Routines/Index", inertia.Props{
		"today":  today.String(),
		"groups": groups,
		"later":  later,
	})
}
