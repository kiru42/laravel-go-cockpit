package brain

import (
	"time"
	_ "time/tzdata"

	"go.laravel.com/date"
)

var paris = mustLocation("Europe/Paris")

// Today is the brain's day: the calendar day in Paris at instant now.
func Today(now time.Time) date.Date {
	return date.Of(now.In(paris))
}

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}
