package folders

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/brain"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	all, err := services.From(r).Brain.Folders()
	if err != nil {
		return web.Fail(err)
	}
	areas, projects := []brain.Folder{}, []brain.Folder{}
	for _, f := range all {
		if f.Kind == "area" {
			areas = append(areas, f)
		} else {
			projects = append(projects, f)
		}
	}

	return inertia.Render("Folders/Index", inertia.Props{"areas": areas, "projects": projects})
}
