package whatsapp

import (
	"context"
	"fmt"
	"sync"
)

// Fake is a client for tests and demos: fictional messages pushed by Receive, sends recorded, no network.
type Fake struct {
	mu        sync.Mutex
	events    chan Event
	connected bool
	Sent      []Message
}

func NewFake() *Fake { return &Fake{events: make(chan Event, 64)} }

func (f *Fake) Connect(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connected = true
	return nil
}

func (f *Fake) Events() <-chan Event { return f.events }

// Receive delivers a fictional incoming message.
func (f *Fake) Receive(m Message) { f.events <- Event{Message: &m} }

func (f *Fake) Send(_ context.Context, chat, text string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.connected {
		return "", ErrNotConnected
	}
	id := fmt.Sprintf("fake-%d", len(f.Sent)+1)
	f.Sent = append(f.Sent, Message{ID: id, Chat: chat, Text: text, FromMe: true})
	return id, nil
}

func (f *Fake) Logout(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.connected = false
	return nil
}
