package feature_test

import "testing"

func TestTodayShowsTheLoadTheNextTaskAndSevenDays(t *testing.T) {
	client := onMonday(t)

	client.Get("/today").
		AssertOK().
		AssertInertia("Today/Index").
		AssertProp("load.phrase", "1h prévues · 30 min en retard · 6h libres · reste 4h30").
		AssertProp("load.level", "ok").
		AssertProp("next.todo.text", "Write the overdue report").
		AssertProp("next.why.0", "en retard").
		AssertProp("week.1.day", "2026-12-08").
		AssertProp("week.1.cap", 30).
		AssertProp("dueNow.0.text", "Write the overdue report").
		AssertProp("dueNow.1.text", "Call the bank today")
}

func TestThePlannerZoomsDayThreeDaysWeekAndMonth(t *testing.T) {
	client := onMonday(t)

	client.Get("/week").AssertOK().AssertInertia("Week/Index").AssertProp("zoom", "week").AssertProp("days.0.day", "2026-12-07").AssertProp("days.6.day", "2026-12-13")
	client.Get("/week?zoom=day&start=2026-12-08").AssertProp("days.0.day", "2026-12-08").AssertPropMissing("days.1")
	client.Get("/week?zoom=3days").AssertPropMissing("days.3").AssertProp("next", "2026-12-10").AssertProp("prev", "2026-12-04")
	client.Get("/week?zoom=month").AssertProp("days.0.day", "2026-12-01").AssertProp("days.30.day", "2026-12-31").AssertPropMissing("days.31").AssertProp("lead", 1)
	client.Get("/week?zoom=year").AssertProp("zoom", "week")
}

func TestAnOverloadedDayIsRed(t *testing.T) {
	// Tuesday has 30 min free; the 2h beta moved there runs past it
	client, dir := writable(t)
	ref := todoRef(t, dir, "Ship the beta")
	ref.Set("day", "2026-12-08")
	client.Post("/postponements", ref)
	client.Get("/week?zoom=day&start=2026-12-08").
		AssertProp("days.0.level", "over").
		AssertProp("days.0.phrase", "2h10 prévues · 30 min libres · dépasse de 1h40 — au-delà du temps libre")
}
