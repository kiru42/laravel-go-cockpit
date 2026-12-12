package health

import (
	"runtime/debug"

	"go.laravel.com/web"
)

// Version is set at build time by the deploy script (-ldflags "-X app/handlers/health.Version=…"); otherwise the commit.
var Version = ""

func Show(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok", "version": version()})
}

func version() string {
	if Version != "" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	rev, dirty := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if rev == "" {
		return "dev"
	}
	if dirty {
		rev += "-dirty"
	}

	return rev
}
