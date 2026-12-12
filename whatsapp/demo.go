package whatsapp

import "time"

// Demo fills a fake client with fictional conversations (tests and the dev demo only).
func Demo(f *Fake) int {
	at := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	msgs := []Message{
		{ID: "demo-1", Chat: "10000000002@s.whatsapp.net", ChatName: "Bob Fictif", Sender: "10000000002@s.whatsapp.net", Text: "Tu as reçu le document ?", At: at},
		{ID: "demo-2", Chat: "10000000001@s.whatsapp.net", ChatName: "Alice Exemple", Sender: "10000000001@s.whatsapp.net", Text: "Salut ! On se voit demain ?", At: at.Add(time.Hour)},
	}
	for _, m := range msgs {
		f.Receive(m)
	}
	return len(msgs)
}
