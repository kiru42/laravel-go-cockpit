// Package ask answers a question from the brain's passages through an LLM engine. The engine is an interface: the
// Claude API when a key file is configured, none otherwise (« Demander au brain » then says it is not set up).
package ask

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"app/brain"
)

// Reply is an engine's answer and what it cost.
type Reply struct {
	Text    string
	Model   string
	CostUSD float64
}

// Engine answers one prompt.
type Engine interface {
	Name() string
	Complete(ctx context.Context, system, user string) (Reply, error)
}

// Answer is what « Demander au brain » shows: the text and the notes it cites.
type Answer struct {
	Text    string          `json:"text"`
	Sources []brain.Passage `json:"sources"`
	Model   string          `json:"model"`
	CostUSD float64         `json:"costUsd"`
	Found   bool            `json:"found"`
}

// ErrNotConfigured: no engine on this instance.
var ErrNotConfigured = errors.New("ask: no engine configured")

// Ask finds the passages, asks the engine, keeps only the citations of real passages. It never writes the brain.
func Ask(ctx context.Context, e Engine, lib *brain.Library, question string) (Answer, error) {
	if e == nil {
		return Answer{}, ErrNotConfigured
	}
	passages := lib.Passages(brain.QuestionWords(question))
	if len(passages) == 0 {
		return Answer{Text: brain.NotFound, Sources: []brain.Passage{}}, nil
	}
	system, user := brain.AskPrompt(question, passages)
	r, err := e.Complete(ctx, system, user)
	if err != nil {
		return Answer{}, err
	}
	sources := brain.CitedSources(r.Text, passages)
	return Answer{Text: r.Text, Sources: sources, Model: r.Model, CostUSD: r.CostUSD, Found: len(sources) > 0}, nil
}

// Claude calls the Anthropic Messages API with a key read from a file (never from the repository, never logged).
type Claude struct {
	KeyFile string
	Model   string
	BaseURL string
	Client  *http.Client
}

func (c *Claude) Name() string { return "claude-api" }

func (c *Claude) Complete(ctx context.Context, system, user string) (Reply, error) {
	key, err := os.ReadFile(c.KeyFile)
	if err != nil || strings.TrimSpace(string(key)) == "" {
		return Reply{}, ErrNotConfigured
	}
	model := c.Model
	if model == "" {
		model = "claude-haiku-4-5"
	}
	base := c.BaseURL
	if base == "" {
		base = "https://api.anthropic.com"
	}
	body, _ := json.Marshal(map[string]any{
		"model": model, "max_tokens": 700, "system": system,
		"messages": []map[string]string{{"role": "user", "content": user}},
	})
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return Reply{}, err
	}
	req.Header.Set("x-api-key", strings.TrimSpace(string(key)))
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return Reply{}, fmt.Errorf("ask: engine unreachable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Reply{}, fmt.Errorf("ask: engine answered %d", res.StatusCode)
	}
	var j struct {
		Content []struct {
			Type, Text string
		}
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&j); err != nil {
		return Reply{}, err
	}
	var text strings.Builder
	for _, c := range j.Content {
		if c.Type == "text" {
			text.WriteString(c.Text)
		}
	}
	if strings.TrimSpace(text.String()) == "" {
		return Reply{}, errors.New("ask: empty answer")
	}
	return Reply{Text: text.String(), Model: model, CostUSD: brain.CostUSD(model, j.Usage.InputTokens, j.Usage.OutputTokens)}, nil
}

// Fake answers with a fixed text: tests and demos, never a network call.
type Fake struct {
	Text   string
	Calls  int
	Prompt string
}

func (f *Fake) Name() string { return "fake" }

func (f *Fake) Complete(_ context.Context, _, user string) (Reply, error) {
	f.Calls++
	f.Prompt = user
	return Reply{Text: f.Text, Model: "fake", CostUSD: 0.001}, nil
}
