package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS chats (jid TEXT PRIMARY KEY, name TEXT NOT NULL DEFAULT '', last_at INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS messages (chat TEXT NOT NULL, id TEXT NOT NULL, sender TEXT NOT NULL DEFAULT '',
	from_me INTEGER NOT NULL DEFAULT 0, text TEXT NOT NULL DEFAULT '', at INTEGER NOT NULL, PRIMARY KEY (chat, id));
CREATE INDEX IF NOT EXISTS messages_chat_at ON messages (chat, at);
CREATE TABLE IF NOT EXISTS drafts (chat TEXT PRIMARY KEY, text TEXT NOT NULL, updated_at INTEGER NOT NULL);
`

// Chat is a conversation of the inbox, newest first.
type Chat struct {
	JID  string    `json:"jid"`
	Name string    `json:"name"`
	Last string    `json:"last"`
	At   time.Time `json:"at"`
}

// Inbox keeps the messages of a client in its own SQLite file (dir 0700, file 0600) and sends only when asked.
type Inbox struct {
	db     *sql.DB
	client Client

	mu        sync.Mutex
	cond      *sync.Cond
	seen      int
	connected bool
	started   bool
}

// OpenInbox opens (or creates) dir/messages.db for client. Nothing connects until Connect.
func OpenInbox(dir string, client Client) (*Inbox, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, err
	}
	file := filepath.Join(dir, "messages.db")
	f, err := os.OpenFile(file, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	if err := os.Chmod(file, 0o600); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+file+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}
	in := &Inbox{db: db, client: client}
	in.cond = sync.NewCond(&in.mu)
	return in, nil
}

func (in *Inbox) Close() error { return in.db.Close() }

// Connected says whether the client is connected (sending is possible).
func (in *Inbox) Connected() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.connected
}

// Connect connects the client (an existing link only) and starts storing its events.
func (in *Inbox) Connect(ctx context.Context) error {
	if err := in.client.Connect(ctx); err != nil {
		slog.Warn("whatsapp: not connected", "reason", errorKind(err))
		return err
	}
	in.mu.Lock()
	in.connected = true
	start := !in.started
	in.started = true
	in.mu.Unlock()
	if start {
		go in.run(context.WithoutCancel(ctx))
	}
	slog.Info("whatsapp: connected")
	return nil
}

func errorKind(err error) string {
	switch {
	case errors.Is(err, ErrNotLinked):
		return "not linked"
	case errors.Is(err, ErrNotConnected):
		return "not connected"
	}
	return "error"
}

func (in *Inbox) run(ctx context.Context) {
	for e := range in.client.Events() {
		switch {
		case e.Message != nil:
			if err := in.store(ctx, *e.Message); err != nil {
				slog.Warn("whatsapp: message not stored", "id", e.Message.ID)
			}
		case e.LoggedOut:
			in.mu.Lock()
			in.connected = false
			in.mu.Unlock()
			slog.Warn("whatsapp: logged out")
		}
		in.mu.Lock()
		in.seen++
		in.cond.Broadcast()
		in.mu.Unlock()
	}
}

// Wait blocks until n events were handled (tests), at most two seconds.
func (in *Inbox) Wait(n int) {
	done := make(chan struct{})
	go func() {
		in.mu.Lock()
		for in.seen < n {
			in.cond.Wait()
		}
		in.mu.Unlock()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}

func (in *Inbox) store(ctx context.Context, m Message) error {
	if m.At.IsZero() {
		m.At = time.Now()
	}
	tx, err := in.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO messages (chat, id, sender, from_me, text, at) VALUES (?, ?, ?, ?, ?, ?)`,
		m.Chat, m.ID, m.Sender, m.FromMe, m.Text, m.At.UnixMilli())
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO chats (jid, name, last_at) VALUES (?, ?, ?)
		ON CONFLICT (jid) DO UPDATE SET name = CASE WHEN excluded.name <> '' THEN excluded.name ELSE chats.name END,
		last_at = MAX(chats.last_at, excluded.last_at)`, m.Chat, m.ChatName, m.At.UnixMilli()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		slog.Info("whatsapp: message stored", "id", m.ID, "fromMe", m.FromMe)
	}
	return nil
}

// Chats lists the conversations, the most recent first, with their last message.
func (in *Inbox) Chats(ctx context.Context) ([]Chat, error) {
	rows, err := in.db.QueryContext(ctx, `SELECT c.jid, c.name, c.last_at,
		COALESCE((SELECT text FROM messages m WHERE m.chat = c.jid ORDER BY at DESC LIMIT 1), '')
		FROM chats c ORDER BY c.last_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Chat{}
	for rows.Next() {
		var c Chat
		var at int64
		if err := rows.Scan(&c.JID, &c.Name, &at, &c.Last); err != nil {
			return nil, err
		}
		c.At = time.UnixMilli(at)
		if c.Name == "" {
			c.Name = c.JID
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Messages are a chat's last 200 messages, oldest first.
func (in *Inbox) Messages(ctx context.Context, chat string) ([]Message, error) {
	rows, err := in.db.QueryContext(ctx, `SELECT id, chat, sender, from_me, text, at FROM
		(SELECT * FROM messages WHERE chat = ? ORDER BY at DESC LIMIT 200) ORDER BY at`, chat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		var m Message
		var at int64
		if err := rows.Scan(&m.ID, &m.Chat, &m.Sender, &m.FromMe, &m.Text, &at); err != nil {
			return nil, err
		}
		m.At = time.UnixMilli(at)
		out = append(out, m)
	}
	return out, rows.Err()
}

// Draft is a chat's saved draft ("" when none).
func (in *Inbox) Draft(ctx context.Context, chat string) (string, error) {
	var text string
	err := in.db.QueryRowContext(ctx, `SELECT text FROM drafts WHERE chat = ?`, chat).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return text, err
}

// SaveDraft keeps a draft for a chat (an empty text removes it). Nothing is sent.
func (in *Inbox) SaveDraft(ctx context.Context, chat, text string) error {
	if text == "" {
		_, err := in.db.ExecContext(ctx, `DELETE FROM drafts WHERE chat = ?`, chat)
		return err
	}
	_, err := in.db.ExecContext(ctx, `INSERT INTO drafts (chat, text, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (chat) DO UPDATE SET text = excluded.text, updated_at = excluded.updated_at`, chat, text, time.Now().UnixMilli())
	if err == nil {
		slog.Info("whatsapp: draft saved", "chat", chat, "chars", len([]rune(text)))
	}
	return err
}

// Send sends text to chat — called only from the owner's click — stores it and clears the chat's draft.
func (in *Inbox) Send(ctx context.Context, chat, text string) (string, error) {
	if !in.Connected() {
		return "", ErrNotConnected
	}
	if text == "" {
		return "", fmt.Errorf("whatsapp: empty message")
	}
	id, err := in.client.Send(ctx, chat, text)
	if err != nil {
		slog.Warn("whatsapp: send failed", "chat", chat)
		return "", err
	}
	slog.Info("whatsapp: sent", "id", id, "chat", chat)
	if err := in.store(ctx, Message{ID: id, Chat: chat, FromMe: true, Text: text, At: time.Now()}); err != nil {
		return id, err
	}
	return id, in.SaveDraft(ctx, chat, "")
}
