// Package accesstest is a fake Cloudflare Access team for tests: it serves its certs over HTTP and signs tokens.
package accesstest

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	Audience = "test-audience"
	Email    = "owner@example.com"
)

type key struct {
	id  string
	rsa *rsa.PrivateKey
}

// Team is a fake team at URL: GET URL/cdn-cgi/access/certs answers its public keys.
type Team struct {
	URL      string
	mu       sync.Mutex
	current  key
	served   []key
	stranger key
	fetches  atomic.Int32
}

func NewTeam(t testing.TB) *Team {
	t.Helper()
	team := &Team{current: newKey(t, "key-1"), stranger: newKey(t, "key-stranger")}
	team.served = []key{team.current}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cdn-cgi/access/certs" {
			http.NotFound(w, r)
			return
		}
		team.fetches.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(team.certs())
	}))
	t.Cleanup(srv.Close)
	team.URL = srv.URL

	return team
}

var keyCount atomic.Int32

func newKey(t testing.TB, id string) key {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	return key{id: fmt.Sprintf("%s-%d", id, keyCount.Add(1)), rsa: k}
}

func (team *Team) certs() map[string]any {
	team.mu.Lock()
	defer team.mu.Unlock()
	keys := []map[string]string{}
	for _, k := range team.served {
		keys = append(keys, map[string]string{
			"kid": k.id,
			"kty": "RSA",
			"alg": "RS256",
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(k.rsa.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(k.rsa.E)).Bytes()),
		})
	}

	return map[string]any{"keys": keys}
}

// Fetches counts the requests for the team's certs.
func (team *Team) Fetches() int { return int(team.fetches.Load()) }

// Rotate signs with a new key from now on and serves it next to the old one, as Cloudflare does.
func (team *Team) Rotate() {
	k := key{id: fmt.Sprintf("key-%d", keyCount.Add(1))}
	var err error
	if k.rsa, err = rsa.GenerateKey(rand.Reader, 2048); err != nil {
		panic(err)
	}
	team.mu.Lock()
	defer team.mu.Unlock()
	team.current = k
	team.served = append(team.served, k)
}

// Claims are those of a valid Access token for the owner, valid for an hour.
func (team *Team) Claims() jwt.MapClaims {
	now := time.Now()

	return jwt.MapClaims{
		"aud":   []string{Audience},
		"iss":   team.URL,
		"email": Email,
		"sub":   "user-id",
		"iat":   now.Unix(),
		"nbf":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
		"type":  "app",
	}
}

// Token signs claims with the team's current key.
func (team *Team) Token(claims jwt.MapClaims) string {
	team.mu.Lock()
	k := team.current
	team.mu.Unlock()

	return sign(k, claims)
}

// TokenSignedByStranger signs claims with a key the team never served.
func (team *Team) TokenSignedByStranger(claims jwt.MapClaims) string {
	return sign(team.stranger, claims)
}

// TokenHS256 signs claims with HMAC, using the team key's public modulus as the secret (the classic alg confusion).
func (team *Team) TokenHS256(claims jwt.MapClaims) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tok.Header["kid"] = team.current.id
	s, err := tok.SignedString(team.current.rsa.N.Bytes())
	if err != nil {
		panic(err)
	}

	return s
}

// TokenNone is an unsigned token.
func (team *Team) TokenNone(claims jwt.MapClaims) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tok.Header["kid"] = team.current.id
	s, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		panic(err)
	}

	return s
}

func sign(k key, claims jwt.MapClaims) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = k.id
	s, err := tok.SignedString(k.rsa)
	if err != nil {
		panic(err)
	}

	return s
}
