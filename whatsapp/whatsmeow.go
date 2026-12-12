package whatsapp

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

// Whatsmeow is the real client (go.mau.fi/whatsmeow), its session in dir/session.db — never the TS cockpit's. It is
// built only with WHATSAPP_ENABLED=true. It never links a device: without a linked one, Connect returns ErrNotLinked
// (the link — choosing which device to remove, then a QR scan — is done by the owner).
type Whatsmeow struct {
	container *sqlstore.Container
	cli       *whatsmeow.Client
	events    chan Event
}

// NewWhatsmeow opens the session store (dir 0700, file 0600). No network until Connect.
func NewWhatsmeow(ctx context.Context, dir string) (*Whatsmeow, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "session.db")
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	db, err := sql.Open("sqlite", "file:"+file+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	c := sqlstore.NewWithDB(db, "sqlite3", waLog.Noop)
	if err := c.Upgrade(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return &Whatsmeow{container: c, events: make(chan Event, 256)}, nil
}

func (w *Whatsmeow) Connect(ctx context.Context) error {
	device, err := w.container.GetFirstDevice(ctx)
	if err != nil {
		return err
	}
	if device.ID == nil {
		return ErrNotLinked
	}
	w.cli = whatsmeow.NewClient(device, waLog.Noop)
	w.cli.AddEventHandler(w.handle)
	return w.cli.Connect()
}

func (w *Whatsmeow) handle(evt any) {
	switch e := evt.(type) {
	case *events.Message:
		text := e.Message.GetConversation()
		if text == "" {
			text = e.Message.GetExtendedTextMessage().GetText()
		}
		if text == "" {
			return
		}
		w.events <- Event{Message: &Message{ID: e.Info.ID, Chat: e.Info.Chat.String(), ChatName: e.Info.PushName,
			Sender: e.Info.Sender.String(), FromMe: e.Info.IsFromMe, Text: text, At: e.Info.Timestamp}}
	case *events.LoggedOut:
		w.events <- Event{LoggedOut: true}
	}
}

func (w *Whatsmeow) Events() <-chan Event { return w.events }

func (w *Whatsmeow) Send(ctx context.Context, chat, text string) (string, error) {
	if w.cli == nil || !w.cli.IsLoggedIn() {
		return "", ErrNotConnected
	}
	jid, err := types.ParseJID(chat)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := w.cli.SendMessage(ctx, jid, &waE2E.Message{Conversation: proto.String(text)})
	return resp.ID, err
}

func (w *Whatsmeow) Logout(ctx context.Context) error {
	if w.cli == nil {
		return ErrNotConnected
	}
	return w.cli.Logout(ctx)
}
