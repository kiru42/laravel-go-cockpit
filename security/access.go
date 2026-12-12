package security

import (
	"log/slog"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/access"
	"app/services"
)

// HealthPath answers without a token, for GET and HEAD only.
const HealthPath = "/healthz"

// RequireAccess refuses (403) every request without a valid Cloudflare Access token, except reading /healthz.
// Without a verifier it lets requests through only in local development (the dev bypass); anything else is refused.
type RequireAccess struct{}

func (RequireAccess) Handle(r *web.Request, next web.Next) *web.Response {
	if r.URL.Path == HealthPath && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		return next(r)
	}

	verifier := services.From(r).Access
	if verifier == nil {
		if config.From(r).App.Env == config.Local {
			return next(r)
		}
		return web.Abort(http.StatusForbidden)
	}

	if _, err := verifier.Verify(r.Context(), r.Header.Get(access.Header)); err != nil {
		slog.WarnContext(r, "Access refused.", "reason", err.Error(), "ip", r.IP(), "path", r.URL.Path)
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
