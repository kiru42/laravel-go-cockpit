package bootstrap

import (
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
)

// trustedHosts: the public host of APP_URL, and the loopback names nginx and the health checks use.
func trustedHosts(cfg *config.Config) []string {
	hosts := []string{"127.0.0.1", "localhost"}
	if u, err := url.Parse(cfg.App.URL); err == nil && u.Hostname() != "" {
		hosts = append(hosts, u.Hostname())
	}

	return hosts
}

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.Bare,
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// nginx on the same host is the only proxy whose X-Forwarded-* are believed
			m.Proxies = []string{"127.0.0.1/32", "::1/128"}
			m.Replace(middleware.TrustHosts{Hosts: trustedHosts(cfg)})

			m.Remove(middleware.SecurityHeaders{})
			m.Global.Prepend(security.Headers{})
			m.Global.Prepend(security.RequestLog{})
			m.Global.Append(security.RequireAccess{})
			m.Global.Append(security.SameSiteWrites{})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	lang := "fr"
	if c, err := r.Cookie("lang"); err == nil && c.Value == "en" {
		lang = "en"
	}
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"lang":   lang,
	}, nil
}
