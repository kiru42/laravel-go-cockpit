package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/health"
	"app/security"
)

// Bare routes: no session, no CSRF. /healthz is the only path read without a Cloudflare Access token.
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get(security.HealthPath, health.Show)
}
