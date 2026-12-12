// Package security holds the middleware every request goes through: Cloudflare Access, the security headers, the
// refusal of writes sent by another site, and the request log.
package security

import (
	"net/url"
	"strings"

	"go.laravel.com/web"
)

// ContentSecurityPolicy: the app's own scripts, styles, fonts, images and requests only; no inline script (Inertia's
// page data is a non-executed JSON block), no eval, never framed. React's style props go through the CSSOM, which
// style-src doesn't restrict.
var ContentSecurityPolicy = strings.Join([]string{
	"default-src 'self'",
	"script-src 'self'",
	"style-src 'self'",
	"img-src 'self' data:",
	"font-src 'self'",
	"connect-src 'self'",
	"manifest-src 'self'",
	"worker-src 'self'",
	"object-src 'none'",
	"base-uri 'none'",
	"form-action 'self'",
	"frame-ancestors 'none'",
}, "; ")

// permissions: every browser feature the cockpit never asks for.
var permissions = strings.Join([]string{
	"camera=()", "microphone=()", "geolocation=()", "payment=()", "usb=()", "serial=()", "bluetooth=()", "hid=()",
	"midi=()", "magnetometer=()", "gyroscope=()", "accelerometer=()", "display-capture=()", "browsing-topics=()",
}, ", ")

// Headers sets the cockpit's security headers on every answer: pages, files, refusals and errors.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	h := res.Header
	h.Set("Content-Security-Policy", ContentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Permissions-Policy", permissions)
	h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

	return res
}

// isForeignWrite: a write a browser says comes from another site (Sec-Fetch-Site cross-site or same-site, or an
// Origin that isn't this host). Reads are never refused; a write without those headers is no browser's.
func isForeignWrite(r *web.Request) bool {
	switch r.Method {
	case "GET", "HEAD", "OPTIONS":
		return false
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
		return true
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)

	return err != nil || u.Host != r.Host
}
