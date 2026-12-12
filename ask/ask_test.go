package ask_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/ask"
	"app/brain"
	"app/brain/braintest"
)

func lib(t *testing.T) *brain.Library {
	l, err := brain.New(braintest.Fixture(), false).Library()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAnAnswerCitesTheNotesItUsed(t *testing.T) {
	f := &ask.Fake{Text: "Les petites habitudes se cumulent [1]. Inventé [9]."}
	a, err := ask.Ask(context.Background(), f, lib(t), "Que disent mes notes sur les habits ?")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Sources) != 1 || a.Sources[0].Title != "Atomic Habits" || !a.Found {
		t.Fatalf("%+v", a)
	}
	if !strings.Contains(f.Prompt, "[1] Atomic Habits") || strings.Contains(f.Prompt, "Passport") {
		t.Fatalf("prompt:\n%s", f.Prompt)
	}
}

func TestNothingFoundAsksNoEngine(t *testing.T) {
	f := &ask.Fake{Text: "x"}
	a, err := ask.Ask(context.Background(), f, lib(t), "zzzqqq ?")
	if err != nil || a.Text != brain.NotFound || f.Calls != 0 {
		t.Fatalf("%+v %v %d", a, err, f.Calls)
	}
	if _, err := ask.Ask(context.Background(), nil, lib(t), "habits"); !errors.Is(err, ask.ErrNotConfigured) {
		t.Fatalf("no engine: %v", err)
	}
}

func TestClaudeSendsTheKeyFromItsFileAndCountsTheCost(t *testing.T) {
	key := filepath.Join(t.TempDir(), "key")
	os.WriteFile(key, []byte("sk-test\n"), 0o600)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "sk-test" {
			w.WriteHeader(401)
			return
		}
		io.WriteString(w, `{"content":[{"type":"text","text":"ok [1]"}],"usage":{"input_tokens":1000000,"output_tokens":0}}`)
	}))
	defer srv.Close()

	r, err := (&ask.Claude{KeyFile: key, BaseURL: srv.URL}).Complete(context.Background(), "s", "u")
	if err != nil || r.Text != "ok [1]" || r.CostUSD != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := (&ask.Claude{KeyFile: "/nope"}).Complete(context.Background(), "s", "u"); !errors.Is(err, ask.ErrNotConfigured) {
		t.Fatalf("missing key: %v", err)
	}
}
