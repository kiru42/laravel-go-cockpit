package access

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const (
	// keysTTL: the team's certs are fetched again after this, even if every kid is known.
	keysTTL = time.Hour
	// refetchEvery: once a fetch missed the kid it was made for, unknown kids wait this long before the next fetch,
	// so forged kids can't flood the team's certs (a real rotation is found by the first fetch after a good one).
	refetchEvery = 30 * time.Second
)

// keySet caches the team's RSA public keys by kid.
type keySet struct {
	url    string
	client *http.Client

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
	missed  bool
}

func newKeySet(url string) *keySet {
	return &keySet{url: url, client: &http.Client{Timeout: 5 * time.Second}}
}

func (ks *keySet) get(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	if kid == "" {
		return nil, errors.New("token has no kid")
	}
	ks.mu.Lock()
	defer ks.mu.Unlock()

	key, known := ks.keys[kid]
	age := time.Since(ks.fetched)
	switch {
	case known && age < keysTTL:
		return key, nil
	case !known && ks.missed && age < refetchEvery:
		return nil, fmt.Errorf("unknown kid %q", kid)
	}

	if err := ks.fetch(ctx); err != nil {
		ks.missed = true
		// Cloudflare unreachable: a key it served before stays good until it answers again
		if known {
			return key, nil
		}
		return nil, err
	}
	key, known = ks.keys[kid]
	ks.missed = !known
	if !known {
		return nil, fmt.Errorf("unknown kid %q", kid)
	}

	return key, nil
}

func (ks *keySet) fetch(ctx context.Context) error {
	ks.fetched = time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ks.url, nil)
	if err != nil {
		return err
	}
	res, err := ks.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetching the team's certs: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("fetching the team's certs: status %d", res.StatusCode)
	}

	var body struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return fmt.Errorf("reading the team's certs: %w", err)
	}

	keys := map[string]*rsa.PublicKey{}
	for _, k := range body.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		n, errN := base64.RawURLEncoding.DecodeString(k.N)
		e, errE := base64.RawURLEncoding.DecodeString(k.E)
		if errN != nil || errE != nil || len(e) > 4 {
			continue
		}
		pub := &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
		if pub.N.BitLen() < 2048 {
			continue
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return errors.New("the team's certs hold no RSA key")
	}
	ks.keys = keys

	return nil
}
