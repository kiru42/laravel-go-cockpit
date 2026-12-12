// Package whatsapp is cockpit-go's WhatsApp connector (whatsmeow): a Client interface (the real whatsmeow adapter,
// or Fake in tests), an inbox kept in its own SQLite file, drafts, and sending only on the owner's click. There is no
// auto-reply. Raw messages never go to git, the brain or the logs (logs carry ids and counts only).
package whatsapp

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotLinked: no device is linked yet (the link — a QR scan — is done by the owner, never automatically).
	ErrNotLinked = errors.New("whatsapp: no linked device")
	// ErrNotConnected: the client is not connected (disabled, not linked, or offline).
	ErrNotConnected = errors.New("whatsapp: not connected")
)

// Message is one WhatsApp message, as the inbox keeps it.
type Message struct {
	ID       string    `json:"id"`
	Chat     string    `json:"chat"`
	ChatName string    `json:"chatName"`
	Sender   string    `json:"sender"`
	FromMe   bool      `json:"fromMe"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
}

// Event is what a client reports: a message, or the end of the session.
type Event struct {
	Message   *Message
	LoggedOut bool
}

// Client is a WhatsApp session. Connect never links a new device; Send is called only from a click.
type Client interface {
	Connect(ctx context.Context) error
	Events() <-chan Event
	Send(ctx context.Context, chat, text string) (id string, err error)
	Logout(ctx context.Context) error
}
