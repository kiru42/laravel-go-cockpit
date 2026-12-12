package feature_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/access"
	"app/tests"
)

func TestARequestWithoutAccessTokenIsRefused(t *testing.T) {
	client, _ := tests.NewVisitor(t)

	for _, path := range []string{"/", "/folders", "/notes?path=projects/alpha/About.md", "/api/version", "/favicon.ico", "/nothing-here"} {
		client.Get(path).AssertStatus(http.StatusForbidden).AssertDontSee("Alpha")
	}
}

func TestAForgedOrForeignTokenIsRefused(t *testing.T) {
	client, team := tests.NewVisitor(t)
	claims := team.Claims()
	expired := team.Claims()
	expired["exp"] = time.Now().Add(-time.Hour).Unix()
	other := team.Claims()
	other["email"] = "someone@example.com"
	wrongAud := team.Claims()
	wrongAud["aud"] = []string{"other-app"}

	for name, token := range map[string]string{
		"garbage":       "forged",
		"stranger key":  team.TokenSignedByStranger(claims),
		"alg none":      team.TokenNone(claims),
		"expired":       team.Token(expired),
		"another email": team.Token(other),
		"wrong aud":     team.Token(wrongAud),
	} {
		t.Run(name, func(t *testing.T) {
			client.WithHeader(access.Header, token).Get("/").AssertStatus(http.StatusForbidden)
		})
	}
}

func TestAValidTokenOfTheTeamPasses(t *testing.T) {
	client, team := tests.NewVisitor(t)

	client.WithHeader(access.Header, team.Token(team.Claims())).Get("/").AssertOK().AssertInertia("Todos/Index")
}

func TestHealthzAnswersWithoutToken(t *testing.T) {
	client, _ := tests.NewVisitor(t)

	res := client.Get("/healthz").AssertOK()

	var body map[string]string
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" || body["version"] == "" {
		t.Fatalf("healthz = %s", res.Body)
	}
}

func TestOnlyReadingHealthzSkipsTheToken(t *testing.T) {
	client, _ := tests.NewVisitor(t)

	client.Post("/healthz", url.Values{}).AssertStatus(http.StatusForbidden)
}

func TestEveryAnswerCarriesTheSecurityHeaders(t *testing.T) {
	client, _ := tests.NewVisitor(t)
	signedIn := tests.New(t)

	for name, res := range map[string]*http.Header{
		"page":    &signedIn.Get("/").AssertOK().Header,
		"refusal": &client.Get("/").Header,
		"healthz": &client.Get("/healthz").Header,
		"404":     &signedIn.Get("/nothing-here").Header,
	} {
		t.Run(name, func(t *testing.T) {
			h := *res
			csp := h.Get("Content-Security-Policy")
			for _, part := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'", "object-src 'none'", "base-uri 'none'"} {
				if !strings.Contains(csp, part) {
					t.Errorf("CSP %q misses %q", csp, part)
				}
			}
			if strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
				t.Errorf("CSP allows unsafe sources: %q", csp)
			}
			want := map[string]string{
				"X-Content-Type-Options":     "nosniff",
				"X-Frame-Options":            "DENY",
				"Referrer-Policy":            "same-origin",
				"Cross-Origin-Opener-Policy": "same-origin",
			}
			for k, v := range want {
				if h.Get(k) != v {
					t.Errorf("%s = %q, want %q", k, h.Get(k), v)
				}
			}
			if !strings.HasPrefix(h.Get("Strict-Transport-Security"), "max-age=") {
				t.Errorf("no HSTS")
			}
			if !strings.Contains(h.Get("Permissions-Policy"), "camera=()") {
				t.Errorf("Permissions-Policy = %q", h.Get("Permissions-Policy"))
			}
		})
	}
}

func TestTheHomePageLoadsNoThirdPartyResource(t *testing.T) {
	tests.New(t).Get("/").AssertOK().AssertDontSee("https://").AssertDontSee("<script>")
}

func TestAWriteFromAnotherSiteIsRefused(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Sec-Fetch-Site", "cross-site").Post("/", url.Values{}).AssertStatus(http.StatusForbidden)
	client.WithHeader("Sec-Fetch-Site", "same-site").Post("/", url.Values{}).AssertStatus(http.StatusForbidden)
	client.WithHeader("Origin", "https://evil.example").Post("/", url.Values{}).AssertStatus(http.StatusForbidden)
}
