// Package push sends Web Push notifications (VAPID) to the subscriptions the settings page saved. The keys belong to
// cockpit-go (made on first use in the data folder), never the TS cockpit's.
package push

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	webpush "github.com/SherClockHolmes/webpush-go"

	"app/brain"
)

// Subscription is what the browser's PushManager gives.
type Subscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// ErrGone: the push service says the subscription no longer exists (it is removed).
var ErrGone = errors.New("push: subscription gone")

// Sender delivers one notification to one subscription.
type Sender interface {
	Send(ctx context.Context, s Subscription, p brain.Push) error
}

// Keys are the VAPID key pair.
type Keys struct {
	Public  string `json:"public"`
	Private string `json:"private"`
}

var keysMu sync.Mutex

// LoadKeys reads the VAPID keys from file, making them (0600) on first use.
func LoadKeys(file string) (Keys, error) {
	keysMu.Lock()
	defer keysMu.Unlock()
	var k Keys
	if b, err := os.ReadFile(file); err == nil && json.Unmarshal(b, &k) == nil && k.Public != "" {
		return k, nil
	}
	priv, pub, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return Keys{}, err
	}
	k = Keys{Public: pub, Private: priv}
	b, _ := json.Marshal(k)
	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return Keys{}, err
	}
	return k, os.WriteFile(file, b, 0o600)
}

// WebPush sends through the browsers' push services.
type WebPush struct {
	Keys    Keys
	Subject string
}

func (w WebPush) Send(ctx context.Context, s Subscription, p brain.Push) error {
	payload, _ := json.Marshal(p)
	res, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: s.Endpoint, Keys: webpush.Keys{P256dh: s.P256dh, Auth: s.Auth},
	}, &webpush.Options{Subscriber: w.Subject, VAPIDPublicKey: w.Keys.Public, VAPIDPrivateKey: w.Keys.Private, TTL: 3600, Topic: p.Tag})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusGone || res.StatusCode == http.StatusNotFound:
		return ErrGone
	case res.StatusCode >= 300:
		return fmt.Errorf("push: service answered %d", res.StatusCode)
	}
	return nil
}

// Fake records what would be sent: tests, and dev when asked.
type Fake struct {
	mu   sync.Mutex
	Sent []brain.Push
	Gone map[string]bool
}

func (f *Fake) Send(_ context.Context, s Subscription, p brain.Push) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Gone[s.Endpoint] {
		return ErrGone
	}
	f.Sent = append(f.Sent, p)
	return nil
}
