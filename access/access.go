// Package access checks that a request comes from the owner through Cloudflare Access: the Cf-Access-Jwt-Assertion
// token must be signed (RS256) by one of the team's keys, for this application (aud), by the team (iss), still valid
// (exp, nbf) and for an allowed email. Anything else is refused: the app fails closed.
package access

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
)

// Header is the token Cloudflare Access adds to every request it lets through.
const Header = "Cf-Access-Jwt-Assertion"

// Leeway is the clock skew tolerated on exp and nbf.
const Leeway = 30 * time.Second

// Settings: Bypass skips the check (local development on 127.0.0.1 only); otherwise Team
// (https://<team>.cloudflareaccess.com), Audience (the Access application's AUD tag) and the Allowed emails, lower case.
type Settings struct {
	Bypass   bool
	Team     string
	Audience string
	Allowed  []string
}

// SettingsFromEnv reads ACCESS_*; a missing or unsafe setting is recorded on env, so the application refuses to start.
// The AUD tag is never echoed in an error.
func SettingsFromEnv(env *config.Env) Settings {
	appEnv := config.Environment(env.String("APP_ENV", string(config.Production)))
	host := env.String("SERVER_HOST", "")

	s := Settings{
		Bypass: env.Value("ACCESS_DEV_BYPASS", false, func(v string) (bool, error) {
			on := slices.Contains([]string{"true", "1", "on", "yes"}, strings.ToLower(v))
			if on && (appEnv != config.Local || host != "127.0.0.1") {
				return false, errors.New("is only allowed with APP_ENV=local and SERVER_HOST=127.0.0.1")
			}
			return on, nil
		}),
		Allowed: []string{"owner@example.com"},
	}
	if list := env.List("ACCESS_ALLOWED_EMAILS"); len(list) > 0 {
		s.Allowed = nil
		for _, e := range list {
			s.Allowed = append(s.Allowed, strings.ToLower(e))
		}
	}
	if s.Bypass {
		return s
	}

	env.Require("ACCESS_TEAM_DOMAIN")
	s.Team = env.Value("ACCESS_TEAM_DOMAIN", "", func(v string) (string, error) {
		u, err := url.Parse(v)
		if err != nil || u.Host == "" || strings.Trim(u.Path, "/") != "" {
			return "", errors.New("isn't the team's https:// address")
		}
		// the fake team of the tests is plain HTTP
		if u.Scheme != "https" && (u.Scheme != "http" || appEnv != config.Testing) {
			return "", errors.New("isn't the team's https:// address")
		}
		return u.Scheme + "://" + u.Host, nil
	})
	s.Audience = env.Require("ACCESS_AUD")

	return s
}

// Verifier checks Access tokens against the team's certs.
type Verifier struct {
	settings Settings
	keys     *keySet
	parser   *jwt.Parser
}

func NewVerifier(s Settings) *Verifier {
	return &Verifier{
		settings: s,
		keys:     newKeySet(s.Team + "/cdn-cgi/access/certs"),
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			jwt.WithAudience(s.Audience),
			jwt.WithIssuer(s.Team),
			jwt.WithExpirationRequired(),
			jwt.WithLeeway(Leeway),
		),
	}
}

// Verify returns the token's email when the token is valid for this application and the email is allowed.
func (v *Verifier) Verify(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", errors.New("no token")
	}
	if v.settings.Audience == "" || v.settings.Team == "" {
		return "", errors.New("access is not configured")
	}

	claims := jwt.MapClaims{}
	_, err := v.parser.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return v.keys.get(ctx, kid)
	})
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	email, _ := claims["email"].(string)
	email = strings.ToLower(email)
	if email == "" || !slices.Contains(v.settings.Allowed, email) {
		return "", errors.New("email not allowed")
	}

	return email, nil
}
