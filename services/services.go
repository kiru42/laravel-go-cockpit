package services

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"

	"app/access"
	"app/ask"
	"app/brain"
	"app/calendar"
	"app/push"
	"app/whatsapp"
)

type Services struct {
	Brain *brain.Brain
	// Access is nil only with the local dev bypass (APP_ENV=local, SERVER_HOST=127.0.0.1, ACCESS_DEV_BYPASS=true).
	Access *access.Verifier
	// Ask is nil when no engine is configured: « Demander au brain » then says so.
	Ask       ask.Engine
	AskCapUSD float64
	AskPerHr  int
	// Push sends the notifications; PushKeysFile holds cockpit-go's own VAPID keys (made on first use).
	Push         push.Sender
	PushKeysFile string
	PushSubject  string
	// Calendar is nil when this instance has no agenda (no Google credentials): busy time counts 0.
	Calendar calendar.Source
	// WhatsApp is nil while the connector is disabled (no WHATSAPP_ENABLED=true): the page then says it is not linked.
	WhatsApp *whatsapp.Inbox
}

func New(env *config.Env, app *laravel.App) Services {
	s := Services{
		Brain: brain.New(env.String("BRAIN_PATH", "storage/brain"), env.Bool("BRAIN_SHOW_PRIVATE", false)),
	}
	s.AskCapUSD = float64(env.Int("ASK_CAP_CENTS", 500)) / 100
	s.AskPerHr = env.Int("ASK_PER_HOUR", 20)
	switch {
	case env.String("ASK_ENGINE", "") == "fake" && env.String("APP_ENV", "") == "testing":
		s.Ask = &ask.Fake{Text: env.String("ASK_FAKE_TEXT", "")}
	case env.String("ASK_CLAUDE_KEY_FILE", "") != "":
		s.Ask = &ask.Claude{KeyFile: env.String("ASK_CLAUDE_KEY_FILE", ""), Model: env.String("ASK_CLAUDE_MODEL", "")}
	}
	s.PushKeysFile = env.String("PUSH_KEYS_FILE", "storage/app/vapid.json")
	s.PushSubject = env.String("PUSH_SUBJECT", "mailto:owner@example.com")
	if env.String("PUSH_SENDER", "") == "fake" && env.String("APP_ENV", "") == "testing" {
		s.Push = &push.Fake{}
	}
	if env.String("CALENDAR", "") == "fixed" && env.String("APP_ENV", "") == "testing" {
		s.Calendar = calendar.Fixed{List: []calendar.Event{{Title: "Réunion", Start: "19:00", End: "20:00", Calendar: "Travail"}}}
	}
	s.WhatsApp = openWhatsApp(env)
	if settings := access.SettingsFromEnv(env); !settings.Bypass {
		s.Access = access.NewVerifier(settings)
	}

	return s
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// Planner reads the load of the days from the brain, with the agenda's busy time when an agenda is set up.
func (s *Services) Planner(ctx context.Context, today date.Date) (*brain.Planner, error) {
	p, err := s.Brain.Planner(today)
	if err != nil || s.Calendar == nil {
		return p, err
	}
	p.Busy = func(day date.Date) int {
		events, err := s.Calendar.Events(ctx, day)
		if err != nil {
			return 0
		}
		return calendar.BusyMinutes(events)
	}
	return p, nil
}

// Sender is the push sender: the fake in tests, else Web Push with cockpit-go's own keys.
func (s *Services) Sender() (push.Sender, error) {
	if s.Push != nil {
		return s.Push, nil
	}
	k, err := push.LoadKeys(s.PushKeysFile)
	if err != nil {
		return nil, err
	}
	return push.WebPush{Keys: k, Subject: s.PushSubject}, nil
}

// openWhatsApp: the fake client with fictional chats in tests; the real whatsmeow client only with
// WHATSAPP_ENABLED=true (it connects an existing link and never makes one); otherwise nothing is opened.
func openWhatsApp(env *config.Env) *whatsapp.Inbox {
	ctx := context.Background()
	dir := env.String("WHATSAPP_DIR", "storage/whatsapp")
	switch {
	case env.String("WHATSAPP_CLIENT", "") == "fake" && env.String("APP_ENV", "") == "testing":
		fake := whatsapp.NewFake()
		in, err := whatsapp.OpenInbox(dir, fake)
		if err != nil {
			slog.Warn("whatsapp: fake inbox not opened")
			return nil
		}
		_ = in.Connect(ctx)
		in.Wait(whatsapp.Demo(fake))
		return in
	case env.Bool("WHATSAPP_ENABLED", false):
		client, err := whatsapp.NewWhatsmeow(ctx, dir)
		if err != nil {
			slog.Warn("whatsapp: session store not opened")
			return nil
		}
		in, err := whatsapp.OpenInbox(dir, client)
		if err != nil {
			slog.Warn("whatsapp: inbox not opened")
			return nil
		}
		go func() { _ = in.Connect(ctx) }()
		return in
	}
	return nil
}
