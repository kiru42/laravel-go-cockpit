package whatsapp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"app/whatsapp"
)

func open(t *testing.T) (*whatsapp.Inbox, *whatsapp.Fake, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "whatsapp")
	fake := whatsapp.NewFake()
	in, err := whatsapp.OpenInbox(dir, fake)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close() })
	return in, fake, dir
}

var at = time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)

func TestTheStoreIsItsOwnPrivateFile(t *testing.T) {
	_, _, dir := open(t)
	for path, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "messages.db"): 0o600} {
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != want {
			t.Errorf("%s: %v, want %v", path, st.Mode().Perm(), want)
		}
	}
}

func TestIncomingMessagesAreStoredAndNeverAnswered(t *testing.T) {
	in, fake, _ := open(t)
	ctx := context.Background()
	if err := in.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	fake.Receive(whatsapp.Message{ID: "m1", Chat: "10000000001@s.whatsapp.net", ChatName: "Alice Exemple", Sender: "10000000001@s.whatsapp.net", Text: "Salut !", At: at})
	fake.Receive(whatsapp.Message{ID: "m2", Chat: "10000000002@s.whatsapp.net", ChatName: "Bob Fictif", Text: "On se voit ?", At: at.Add(time.Minute)})
	fake.Receive(whatsapp.Message{ID: "m2", Chat: "10000000002@s.whatsapp.net", ChatName: "Bob Fictif", Text: "On se voit ?", At: at.Add(time.Minute)})
	in.Wait(3)

	chats, err := in.Chats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 2 || chats[0].Name != "Bob Fictif" || chats[0].Last != "On se voit ?" {
		t.Fatalf("%+v", chats)
	}
	msgs, _ := in.Messages(ctx, "10000000002@s.whatsapp.net")
	if len(msgs) != 1 {
		t.Fatalf("dedupe: %+v", msgs)
	}
	if len(fake.Sent) != 0 {
		t.Fatalf("auto-reply: %+v", fake.Sent)
	}
}

func TestADraftIsKeptUntilSentOnClick(t *testing.T) {
	in, fake, _ := open(t)
	ctx := context.Background()
	chat := "10000000001@s.whatsapp.net"
	if _, err := in.Send(ctx, chat, "Bonjour"); err != whatsapp.ErrNotConnected {
		t.Fatalf("send before connect: %v", err)
	}
	_ = in.Connect(ctx)
	if err := in.SaveDraft(ctx, chat, "Bonjour Alice"); err != nil {
		t.Fatal(err)
	}
	if d, _ := in.Draft(ctx, chat); d != "Bonjour Alice" || len(fake.Sent) != 0 {
		t.Fatalf("draft %q sent %v", d, fake.Sent)
	}
	id, err := in.Send(ctx, chat, "Bonjour Alice")
	if err != nil || id == "" {
		t.Fatal(id, err)
	}
	if len(fake.Sent) != 1 || fake.Sent[0].Text != "Bonjour Alice" {
		t.Fatalf("%+v", fake.Sent)
	}
	if d, _ := in.Draft(ctx, chat); d != "" {
		t.Fatalf("draft left: %q", d)
	}
	msgs, _ := in.Messages(ctx, chat)
	if len(msgs) != 1 || !msgs[0].FromMe {
		t.Fatalf("%+v", msgs)
	}
}
