package access_test

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"app/access"
	"app/access/accesstest"
)

func verifier(t *testing.T, team *accesstest.Team) *access.Verifier {
	t.Helper()
	return access.NewVerifier(access.Settings{
		Team:     team.URL,
		Audience: accesstest.Audience,
		Allowed:  []string{"owner@example.com"},
	})
}

func TestAValidTokenOfTheTeamPasses(t *testing.T) {
	team := accesstest.NewTeam(t)

	email, err := verifier(t, team).Verify(context.Background(), team.Token(team.Claims()))
	if err != nil {
		t.Fatalf("valid token refused: %v", err)
	}
	if email != "owner@example.com" {
		t.Fatalf("email = %q", email)
	}
}

func TestTheEmailIsComparedWithoutCase(t *testing.T) {
	team := accesstest.NewTeam(t)
	claims := team.Claims()
	claims["email"] = "Owner@Example.com"

	if _, err := verifier(t, team).Verify(context.Background(), team.Token(claims)); err != nil {
		t.Fatalf("refused: %v", err)
	}
}

func TestBadTokensAreRefused(t *testing.T) {
	team := accesstest.NewTeam(t)
	now := time.Now()

	cases := map[string]func(c jwt.MapClaims){
		"wrong audience":      func(c jwt.MapClaims) { c["aud"] = []string{"another-app"} },
		"no audience":         func(c jwt.MapClaims) { delete(c, "aud") },
		"wrong issuer":        func(c jwt.MapClaims) { c["iss"] = "https://evil.cloudflareaccess.com" },
		"no issuer":           func(c jwt.MapClaims) { delete(c, "iss") },
		"expired":             func(c jwt.MapClaims) { c["exp"] = now.Add(-2 * time.Minute).Unix() },
		"no expiry":           func(c jwt.MapClaims) { delete(c, "exp") },
		"not yet valid":       func(c jwt.MapClaims) { c["nbf"] = now.Add(5 * time.Minute).Unix() },
		"another email":       func(c jwt.MapClaims) { c["email"] = "someone@example.com" },
		"no email":            func(c jwt.MapClaims) { delete(c, "email") },
		"email of wrong type": func(c jwt.MapClaims) { c["email"] = 42 },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			claims := team.Claims()
			change(claims)
			if _, err := verifier(t, team).Verify(context.Background(), team.Token(claims)); err == nil {
				t.Fatal("bad token accepted")
			}
		})
	}
}

func TestASmallClockSkewIsTolerated(t *testing.T) {
	team := accesstest.NewTeam(t)
	claims := team.Claims()
	claims["exp"] = time.Now().Add(-10 * time.Second).Unix()

	if _, err := verifier(t, team).Verify(context.Background(), team.Token(claims)); err != nil {
		t.Fatalf("10 s of skew refused: %v", err)
	}
}

func TestForgedTokensAreRefused(t *testing.T) {
	team := accesstest.NewTeam(t)
	v := verifier(t, team)
	claims := team.Claims()

	forged := map[string]string{
		"missing":          "",
		"garbage":          "not-a-jwt",
		"unknown key":      team.TokenSignedByStranger(claims),
		"HMAC with no key": team.TokenHS256(claims),
		"alg none":         team.TokenNone(claims),
	}
	for name, token := range forged {
		t.Run(name, func(t *testing.T) {
			if _, err := v.Verify(context.Background(), token); err == nil {
				t.Fatal("forged token accepted")
			}
		})
	}
}

func TestANewKeyOfTheTeamIsFetchedOnFirstSight(t *testing.T) {
	team := accesstest.NewTeam(t)
	v := verifier(t, team)
	if _, err := v.Verify(context.Background(), team.Token(team.Claims())); err != nil {
		t.Fatal(err)
	}

	team.Rotate()

	if _, err := v.Verify(context.Background(), team.Token(team.Claims())); err != nil {
		t.Fatalf("token signed with the rotated key refused: %v", err)
	}
	if team.Fetches() != 2 {
		t.Fatalf("certs fetched %d times, want 2", team.Fetches())
	}
}

func TestUnknownKeysDoNotHammerTheTeamsCerts(t *testing.T) {
	team := accesstest.NewTeam(t)
	v := verifier(t, team)
	claims := team.Claims()

	for range 5 {
		_, _ = v.Verify(context.Background(), team.TokenSignedByStranger(claims))
	}

	if team.Fetches() > 2 {
		t.Fatalf("certs fetched %d times for 5 unknown keys", team.Fetches())
	}
}

func TestTheCertsAreCached(t *testing.T) {
	team := accesstest.NewTeam(t)
	v := verifier(t, team)

	for range 3 {
		if _, err := v.Verify(context.Background(), team.Token(team.Claims())); err != nil {
			t.Fatal(err)
		}
	}

	if team.Fetches() != 1 {
		t.Fatalf("certs fetched %d times, want 1", team.Fetches())
	}
}
