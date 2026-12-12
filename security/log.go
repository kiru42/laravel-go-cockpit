package security

import (
	"cmp"
	"log/slog"
	"time"

	"go.laravel.com/web"
)

// RequestLog logs one line per request: method, path (no query string), status, duration and client IP. Never a
// body, a header or a token.
type RequestLog struct{}

func (RequestLog) Handle(r *web.Request, next web.Next) *web.Response {
	started := time.Now()
	res := next(r)
	if r.URL.Path == HealthPath {
		return res
	}
	slog.InfoContext(r, "request",
		"method", r.Method,
		"path", r.URL.Path,
		"status", cmp.Or(res.Status, 200),
		"duration_ms", time.Since(started).Milliseconds(),
		"ip", r.IP(),
	)

	return res
}
