package tests

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"go.laravel.com/laraveltest"

	"app/access"
	"app/access/accesstest"
	"app/bootstrap"
)

// New is a client signed in as the owner: every request carries a valid Cloudflare Access token of a fake team.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	client, team := NewVisitor(t, with...)

	return client.WithHeader(access.Header, team.Token(team.Claims()))
}

// NewVisitor is a client with no Access token, and the fake team that would sign one.
func NewVisitor(t testing.TB, with ...laraveltest.Option) (*laraveltest.Client, *accesstest.Team) {
	team := accesstest.NewTeam(t)
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_NAME":              "Cockpit Go",
			"APP_ENV":               "testing",
			"APP_DEBUG":             "true",
			"BCRYPT_ROUNDS":         "4",
			"BRAIN_PATH":            FixtureBrain(),
			"BRAIN_SHOW_PRIVATE":    "false",
			"BROADCAST_CONNECTION":  "discard",
			"CACHE_STORE":           "memory",
			"DATABASE_URL":          "sqlite:storage/database.sqlite",
			"FEATURE_STORE":         "memory",
			"INERTIA_SSR":           "false",
			"MAIL_MAILER":           "log",
			"OTEL_SDK_DISABLED":     "true",
			"QUEUE_CONNECTION":      "sync",
			"SEARCH_ENGINE":         "database",
			"SESSION_DRIVER":        "memory",
			"SMS_SENDER":            "log",
			"WORKFLOW_STORE":        "memory",
			"ACCESS_DEV_BYPASS":     "false",
			"ACCESS_TEAM_DOMAIN":    team.URL,
			"ACCESS_AUD":            accesstest.Audience,
			"ACCESS_ALLOWED_EMAILS": accesstest.Email,
			"PUSH_SENDER":           "fake",
			"PUSH_KEYS_FILE":        filepath.Join(os.TempDir(), "cockpit-go-test-vapid.json"),
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...), team
}

// FixtureBrain is the tiny brain under tests/fixtures: tests never read the real one...
func FixtureBrain() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "fixtures", "brain")
}
