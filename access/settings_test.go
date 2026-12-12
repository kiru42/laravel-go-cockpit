package access_test

import (
	"strings"
	"testing"

	"go.laravel.com/config"

	"app/access"
)

func TestProductionWithoutAnAudienceRefusesToStart(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "production", "ACCESS_TEAM_DOMAIN": "https://example-team.cloudflareaccess.com"})

	access.SettingsFromEnv(env)

	if err := env.Err(); err == nil || !strings.Contains(err.Error(), "ACCESS_AUD") {
		t.Fatalf("err = %v, want a problem about ACCESS_AUD", err)
	}
}

func TestAnUnsetEnvironmentCountsAsProduction(t *testing.T) {
	env := config.NewEnv(map[string]string{})

	access.SettingsFromEnv(env)

	if env.Err() == nil {
		t.Fatal("no Access settings and no APP_ENV started anyway")
	}
}

func TestTheTeamMustBeHTTPS(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "production", "ACCESS_TEAM_DOMAIN": "http://example-team.cloudflareaccess.com", "ACCESS_AUD": "aud"})

	access.SettingsFromEnv(env)

	if env.Err() == nil {
		t.Fatal("plain HTTP team accepted")
	}
}

func TestProductionSettings(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"APP_ENV":               "production",
		"ACCESS_TEAM_DOMAIN":    "https://example-team.cloudflareaccess.com/",
		"ACCESS_AUD":            "aud",
		"ACCESS_ALLOWED_EMAILS": "A@x.fr, b@y.fr",
	})

	s := access.SettingsFromEnv(env)

	if err := env.Err(); err != nil {
		t.Fatal(err)
	}
	if s.Bypass || s.Team != "https://example-team.cloudflareaccess.com" || s.Audience != "aud" {
		t.Fatalf("settings = %+v", s)
	}
	if strings.Join(s.Allowed, ",") != "a@x.fr,b@y.fr" {
		t.Fatalf("allowed = %v", s.Allowed)
	}
}

func TestOnlyTheOwnerIsAllowedByDefault(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "production", "ACCESS_TEAM_DOMAIN": "https://t.cloudflareaccess.com", "ACCESS_AUD": "aud"})

	s := access.SettingsFromEnv(env)

	if strings.Join(s.Allowed, ",") != "owner@example.com" {
		t.Fatalf("allowed = %v", s.Allowed)
	}
}

func TestTheDevBypassNeedsLocalAndLoopback(t *testing.T) {
	cases := map[string]map[string]string{
		"production":        {"APP_ENV": "production", "SERVER_HOST": "127.0.0.1"},
		"testing":           {"APP_ENV": "testing", "SERVER_HOST": "127.0.0.1"},
		"local on all nics": {"APP_ENV": "local", "SERVER_HOST": "0.0.0.0"},
		"local, no host":    {"APP_ENV": "local", "SERVER_HOST": ""},
	}
	for name, vars := range cases {
		t.Run(name, func(t *testing.T) {
			vars["ACCESS_DEV_BYPASS"] = "true"
			env := config.NewEnv(vars)

			s := access.SettingsFromEnv(env)

			if env.Err() == nil || s.Bypass {
				t.Fatalf("bypass accepted for %v", vars)
			}
		})
	}
}

func TestTheDevBypassOnLocalLoopback(t *testing.T) {
	env := config.NewEnv(map[string]string{"APP_ENV": "local", "SERVER_HOST": "127.0.0.1", "ACCESS_DEV_BYPASS": "true"})

	s := access.SettingsFromEnv(env)

	if err := env.Err(); err != nil {
		t.Fatal(err)
	}
	if !s.Bypass {
		t.Fatal("bypass off")
	}
}
