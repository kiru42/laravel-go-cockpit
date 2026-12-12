// Package calendar is the agenda the planner counts as busy time. Google Calendar needs credentials this service
// does not have: production runs with no agenda (Source nil) until the owner gives cockpit-go its own access. Nothing
// here ever writes a calendar.
package calendar

import (
	"context"
	"fmt"

	"go.laravel.com/date"
)

// Event is a timed event of the day, in minutes inside the day's free window.
type Event struct {
	Title    string `json:"title"`
	Start    string `json:"start"`
	End      string `json:"end"`
	Calendar string `json:"calendar"`
}

// Source reads a day's events (read only).
type Source interface {
	Name() string
	Events(ctx context.Context, day date.Date) ([]Event, error)
}

// Fixed is a source with the same events every day: tests and demos.
type Fixed struct{ List []Event }

func (Fixed) Name() string { return "fixed" }

func (f Fixed) Events(context.Context, date.Date) ([]Event, error) { return f.List, nil }

// BusyMinutes is the time the events take, overlaps merged (a nested session counts once).
func BusyMinutes(events []Event) int {
	type span struct{ a, b int }
	var spans []span
	for _, e := range events {
		a, b := minutes(e.Start), minutes(e.End)
		if a >= 0 && b > a {
			spans = append(spans, span{a, b})
		}
	}
	for i := 1; i < len(spans); i++ {
		for j := i; j > 0 && spans[j].a < spans[j-1].a; j-- {
			spans[j], spans[j-1] = spans[j-1], spans[j]
		}
	}
	total, end := 0, -1
	for _, s := range spans {
		if s.a > end {
			total += s.b - s.a
			end = s.b
		} else if s.b > end {
			total += s.b - end
			end = s.b
		}
	}
	return total
}

func minutes(hm string) int {
	var h, m int
	if _, err := fmt.Sscanf(hm, "%d:%d", &h, &m); err != nil {
		return -1
	}
	return h*60 + m
}
