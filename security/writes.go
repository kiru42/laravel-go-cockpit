package security

import (
	"net/http"

	"go.laravel.com/web"
)

// SameSiteWrites refuses (403) a write another site sent with the owner's session (CWE-352), before anything runs.
// The web group's CSRF token check stays on top of it.
type SameSiteWrites struct{}

func (SameSiteWrites) Handle(r *web.Request, next web.Next) *web.Response {
	if isForeignWrite(r) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
