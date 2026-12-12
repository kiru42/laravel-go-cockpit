package brain

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/date"
)

// Push is one notification: title, body, the page it opens, a tag that replaces an older one.
type Push struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

var shortCutRe = regexp.MustCompile(`[:(]| — `)

// ShortName is a todo or routine as a push names it: its `short`, else its text up to a colon, 30 characters at most.
func ShortName(short, text string) string {
	if short != "" {
		return short
	}
	s := strings.TrimSpace(shortCutRe.Split(strings.ReplaceAll(text, "`", ""), 2)[0])
	if r := []rune(s); len(r) > 30 {
		s = regexp.MustCompile(`\s+\S*$`).ReplaceAllString(string(r[:30]), "") + "…"
	}
	return s
}

// EveningRecap is « Récap du soir »: done today, routines still due, « Humeur ? »; nil when there is
// nothing to say.
func EveningRecap(done, routinesLeft []string, moodLogged bool) *Push {
	var lines []string
	if n := len(done); n > 0 {
		names := strings.Join(done[:min(3, n)], ", ")
		if n > 3 {
			names += fmt.Sprintf(" +%d", n-3)
		}
		if n == 1 {
			lines = append(lines, fmt.Sprintf("✅ %d faite : %s", n, names))
		} else {
			lines = append(lines, fmt.Sprintf("✅ %d faites : %s", n, names))
		}
	}
	if len(routinesLeft) > 0 {
		lines = append(lines, "🔁 Encore : "+strings.Join(routinesLeft, ", "))
	}
	if !moodLogged {
		lines = append(lines, "🙂 Humeur ?")
	}
	if len(lines) == 0 {
		return nil
	}
	return &Push{Title: "🌙 Récap du soir", Body: strings.Join(lines, "\n"), URL: "/today", Tag: "recap"}
}

// Recap reads today's evening recap from the brain (visible parts only).
func (b *Brain) Recap(today date.Date) (*Push, error) {
	var done []string
	err := b.walkFolders(func(rel string) error {
		text, err := os.ReadFile(filepath.Join(b.Root, rel, "Roadmap.md"))
		if err != nil {
			return nil
		}
		for _, raw := range strings.Split(string(text), "\n") {
			if l, ok := ParseLine(raw); ok && l.Indent == "" && l.Every == "" && l.Done && l.DoneOn == today.String() {
				done = append(done, ShortName(l.Short, l.Text))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	routines, err := b.Routines(today)
	if err != nil {
		return nil, err
	}
	var left []string
	for _, r := range routines {
		if r.DueToday && !r.DoneToday {
			short := ""
			if r.Name != r.Text {
				short = r.Name
			}
			left = append(left, ShortName(short, r.Text))
		}
	}
	mood, _ := os.ReadFile(filepath.Join(b.Root, "areas/health/Mood Log.md"))
	logged := regexp.MustCompile(`(?m)^\|\s*` + today.String() + `\s*\|`).Match(mood)
	return EveningRecap(done, left, logged), nil
}
