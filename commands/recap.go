package commands

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/brain"
	"app/models"
	"app/push"
	"app/services"
)

// EveningRecap is `notify:recap`: « Récap du soir » to every subscribed browser.
type EveningRecap struct{}

func (*EveningRecap) Name() string        { return "notify:recap" }
func (*EveningRecap) Description() string { return "Send the evening recap push" }

func (*EveningRecap) Run(ctx context.Context, c *console.Console) error {
	n, err := SendRecap(ctx)
	if err != nil {
		return err
	}
	c.Line("recap sent to " + itoa(n) + " subscription(s)")
	return nil
}

// SendRecap computes today's recap and sends it; a subscription the push service says is gone is removed. Nothing
// to say, or nobody subscribed: nothing sent.
func SendRecap(ctx context.Context) (int, error) {
	s := services.From(ctx)
	subs, err := model.Query[models.PushSubscription]().Get(ctx)
	if err != nil || len(subs) == 0 {
		return 0, err
	}
	p, err := s.Brain.Recap(brain.Today(date.Now(ctx)))
	if err != nil || p == nil {
		return 0, err
	}
	return SendAll(ctx, *p)
}

// SendAll sends one push to every subscription.
func SendAll(ctx context.Context, p brain.Push) (int, error) {
	s := services.From(ctx)
	sender, err := s.Sender()
	if err != nil {
		return 0, err
	}
	subs, err := model.Query[models.PushSubscription]().Get(ctx)
	if err != nil {
		return 0, err
	}
	sent := 0
	var errs []error
	for _, sub := range subs {
		err := sender.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256dh: sub.P256dh, Auth: sub.Auth}, p)
		switch {
		case errors.Is(err, push.ErrGone):
			_ = model.Delete(ctx, &sub)
		case err != nil:
			errs = append(errs, err)
		default:
			sent++
		}
	}
	return sent, errors.Join(errs...)
}

// EndpointHash keys a subscription (an endpoint is too long for a unique index).
func EndpointHash(endpoint string) string {
	h := sha256.Sum256([]byte(endpoint))
	return hex.EncodeToString(h[:])
}

var paris, _ = time.LoadLocation("Europe/Paris")

// AtParis says whether it is hour:00 in Paris: the scheduler counts in UTC, the recap follows Paris time.
func AtParis(hour int) func(ctx context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) {
		return date.Now(ctx).In(paris).Hour() == hour, nil
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for ; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	return s
}
