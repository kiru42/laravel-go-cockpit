package brain

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/date"
)

// CapacityFile holds the free time per weekday and dated overrides.
const CapacityFile = "areas/work-life-balance/Capacity.md"

// Capacity is the free time (minutes) per weekday (`mon`…) and per dated override.
type Capacity struct {
	Days  map[string]int
	Dates map[string]int
}

var (
	capDayRe  = regexp.MustCompile(`(?i)^- (mon|tue|wed|thu|fri|sat|sun):\s*([\dhm]+)`)
	capDateRe = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2}):\s*([\dhm]+)`)
	estMinRe  = regexp.MustCompile(`^(?:(\d+)h)?(?:(\d+)m?)?$`)
)

// ReadCapacity reads Capacity.md as the cockpit does (its defaults when the file or a line is missing). Capacity.md
// is read even when private parts are hidden: it holds hours, not private text.
func (b *Brain) ReadCapacity() Capacity {
	c := Capacity{
		Days:  map[string]int{"mon": 120, "tue": 120, "wed": 120, "thu": 120, "fri": 120, "sat": 90, "sun": 180},
		Dates: map[string]int{},
	}
	text, err := os.ReadFile(filepath.Join(b.Root, CapacityFile))
	if err != nil {
		return c
	}
	for _, l := range strings.Split(string(text), "\n") {
		if m := capDayRe.FindStringSubmatch(l); m != nil {
			c.Days[strings.ToLower(m[1])] = EstMin(m[2])
		} else if m := capDateRe.FindStringSubmatch(l); m != nil {
			c.Dates[m[1]] = EstMin(m[2])
		}
	}
	return c
}

// On is the free time of a day.
func (c Capacity) On(d date.Date) int {
	if v, ok := c.Dates[d.String()]; ok {
		return v
	}
	return c.Days[dow(d)]
}

// EstMin reads an estimate in minutes (« 1h30 » → 90); 0 when unreadable.
func EstMin(est string) int {
	m := estMinRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(est)))
	if est == "" || m == nil {
		return 0
	}
	h, _ := strconv.Atoi("0" + m[1])
	mn, _ := strconv.Atoi("0" + m[2])
	return h*60 + mn
}

// FmtMin says minutes for people: « 45 min », « 1h », « 1h05 ».
func FmtMin(n int) string {
	if n < 60 {
		return strconv.Itoa(n) + " min"
	}
	h, m := n/60, n%60
	if m == 0 {
		return strconv.Itoa(h) + "h"
	}
	return strconv.Itoa(h) + "h" + pad2(m)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

var bookedRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$`)

// LoadDay is where an open todo's estimate counts: its calendar booking, else its do-date, else its
// day due; an undated todo in progress counts today. A past one counts once, on today, as late.
func LoadDay(t Todo, today date.Date) (date.Date, bool, bool) {
	at := ""
	switch {
	case bookedRe.MatchString(t.Planned):
		at = t.Planned[:10]
	case t.Plan != "":
		at = t.Plan
	case dayRe.MatchString(t.Due):
		at = t.Due
	}
	d, ok := ValidDay(at)
	if !ok {
		return today, false, t.Doing
	}
	if d.Before(today) {
		return today, true, true
	}
	return d, false, true
}

// routineLoad is the minutes a routine weighs on day: fixed days exactly, `N/week` spread over the days left this
// week (a later week: N/7 a day), `Nd` projected from the last check-in.
func routineLoad(r Routine, est int, dates, skips []string, today, day date.Date) float64 {
	if est == 0 {
		return 0
	}
	p := parseEvery(r.Every)
	switch p.kind {
	case "sched":
		if p.days[dow(day)] {
			return float64(est)
		}
		return 0
	case "interval":
		if day == today {
			if r.DueToday || r.DoneToday {
				return float64(est)
			}
			return 0
		}
		next := today
		if len(dates) > 0 {
			last, _ := date.Parse(dates[len(dates)-1])
			next = last.AddDays(p.n)
		}
		if !next.After(today) {
			next = today.AddDays(p.n)
		}
		for d := next; !d.After(day); d = d.AddDays(p.n) {
			if d == day {
				return float64(est)
			}
		}
		return 0
	default:
		ws := monday(day)
		if ws != monday(today) {
			return float64(est*p.n) / 7
		}
		done := 0
		for _, d := range dates {
			if d >= ws.String() && d < today.String() {
				done++
			}
		}
		left := max(0, p.n-done)
		daysLeft := 7 - (int(today.Weekday())+6)%7
		if day.Before(today) {
			return 0
		}
		return float64(est*left) / float64(daysLeft)
	}
}

func monday(d date.Date) date.Date { return d.AddDays(-((int(d.Weekday()) + 6) % 7)) }

// Load is one day's load against its free time.
type Load struct {
	Day       string `json:"day"`
	Own       int    `json:"own"`
	Todos     int    `json:"todos"`
	Routines  int    `json:"routines"`
	Late      int    `json:"late"`
	LateCount int    `json:"lateCount"`
	Busy      int    `json:"busy"`
	Total     int    `json:"total"`
	Cap       int    `json:"cap"`
	Left      int    `json:"left"`
	Level     string `json:"level"`
	NoEst     int    `json:"noEst"`
	Phrase    string `json:"phrase"`
	Figure    string `json:"figure"`
	Items     []Todo `json:"items"`
	// Routines of the day (fixed days and due `Nd`); flexible ones are only in the figure.
	RoutineItems []Routine `json:"routineItems"`
}

// Level of a load: red past the free time, amber past 90 %.
func Level(total, cap int) string {
	switch {
	case cap >= 0 && total > cap:
		return "over"
	case cap > 0 && float64(total) > float64(cap)*0.9:
		return "high"
	}
	return "ok"
}

// Planner holds what the load of a day needs: the open todos, the routines with their check-ins, the capacity.
type Planner struct {
	Today    date.Date
	Todos    []Todo
	Routines []Routine
	checkins map[string][]string
	skips    map[string][]string
	Capacity Capacity
	// Busy is the agenda's busy minutes per day (none until the Google agenda).
	Busy func(day date.Date) int
}

// Planner reads everything a day's load needs, private parts hidden as everywhere.
func (b *Brain) Planner(today date.Date) (*Planner, error) {
	todos, err := b.Todos()
	if err != nil {
		return nil, err
	}
	routines, err := b.Routines(today)
	if err != nil {
		return nil, err
	}
	p := &Planner{Today: today, Capacity: b.ReadCapacity(), checkins: map[string][]string{}, skips: map[string][]string{}}
	paused := map[string]bool{}
	folders, _ := b.Folders()
	for _, f := range folders {
		paused[f.Path] = f.Status == "paused"
	}
	for _, t := range todos {
		if !paused[t.Folder] {
			p.Todos = append(p.Todos, t)
		}
	}
	for _, r := range routines {
		if paused[r.Folder] {
			continue
		}
		p.Routines = append(p.Routines, r)
		p.checkins[r.ID], p.skips[r.ID] = r.dates, r.skips
	}
	return p, nil
}

// Day is the load of one day: todos counted there, routines, late todos (today only), the agenda.
func (p *Planner) Day(day date.Date) Load {
	l := Load{Day: day.String(), Items: []Todo{}, RoutineItems: []Routine{}}
	lateMin := 0
	for _, t := range p.Todos {
		at, late, ok := LoadDay(t, p.Today)
		if !ok || at != day {
			continue
		}
		l.Items = append(l.Items, t)
		if late {
			l.LateCount++
		}
		m := EstMin(t.Est)
		if m == 0 {
			l.NoEst++
			continue
		}
		l.Todos += m
		if late {
			lateMin += m
		}
	}
	rmin := 0.0
	for _, r := range p.Routines {
		m := routineLoad(r, EstMin(r.est), p.checkins[r.ID], p.skips[r.ID], p.Today, day)
		rmin += m
		pe := parseEvery(r.Every)
		if (pe.kind == "sched" && pe.days[dow(day)]) || (pe.kind == "interval" && m > 0) {
			l.RoutineItems = append(l.RoutineItems, r)
		}
	}
	l.Routines = int(rmin + 0.5)
	if p.Busy != nil {
		l.Busy = p.Busy(day)
	}
	l.Late = lateMin
	l.Own = l.Todos - lateMin + l.Routines
	l.Total = l.Own + l.Late + l.Busy
	l.Cap = p.Capacity.On(day)
	l.Left = l.Cap - l.Total
	l.Level = Level(l.Todos+l.Routines+l.Busy, l.Cap)
	l.Phrase = phrase(l)
	l.Figure = fig(l.Own+l.Late) + " / " + fig(l.Cap)
	return l
}

func fig(m int) string {
	if m == 0 {
		return "0"
	}
	if m < 60 {
		return strconv.Itoa(m) + "m"
	}
	return FmtMin(m)
}

// phrase says a load as the Jour header does: « 1h55 prévues · 1h en retard · 1h27 d'agenda · 8h libres · reste 3h38 ».
func phrase(l Load) string {
	var parts []string
	if l.Own > 0 || (l.Late == 0 && l.LateCount == 0 && l.Busy == 0) {
		if l.Own > 0 {
			parts = append(parts, FmtMin(l.Own)+" prévues")
		} else {
			parts = append(parts, "rien de prévu")
		}
	}
	if l.Late > 0 {
		parts = append(parts, FmtMin(l.Late)+" en retard")
	} else if l.LateCount > 0 {
		parts = append(parts, strconv.Itoa(l.LateCount)+" en retard")
	}
	if l.Busy > 0 {
		parts = append(parts, FmtMin(l.Busy)+" d'agenda")
	}
	parts = append(parts, FmtMin(l.Cap)+" libres")
	if l.Left >= 0 {
		parts = append(parts, "reste "+FmtMin(l.Left))
	} else {
		parts = append(parts, "dépasse de "+FmtMin(-l.Left))
	}
	s := strings.Join(parts, " · ")
	switch l.Level {
	case "over":
		s += " — au-delà du temps libre"
	case "high":
		s += " — presque plein"
	}
	return s
}

// Score ranks an open todo for « Prochaine tâche » (`@cockpit/core/tasks` score): focus, do-date, booking, due,
// priority, goal. Goals behind their plan (+15) wait for the Objectifs slice.
func Score(t Todo, today date.Date) (int, []string) {
	p := 0
	var why []string
	if t.Doing {
		p += 30
		why = append(why, "en focus")
	}
	if t.Plan == today.String() {
		p += 35
		why = append(why, "prévue aujourd'hui")
	} else if t.Plan != "" && t.Plan < today.String() {
		p += 25
		why = append(why, "prévue et pas faite")
	}
	if len(t.Planned) >= 10 && t.Planned[:10] == today.String() {
		p += 35
		why = append(why, "bloquée à l'agenda")
	}
	if _, end, ok := Period(t.Due); ok {
		dd := today.DaysUntil(end)
		switch {
		case dd < 0:
			p += 50 + min(20, -dd*2)
			why = append(why, "en retard")
		case dd == 0:
			p += 40
			why = append(why, "échéance aujourd'hui")
		case dd <= 7:
			p += 22 - 2*dd
			why = append(why, "échéance dans "+strconv.Itoa(dd)+" j")
		case dd <= 31:
			p += 5
		}
	}
	switch t.Prio {
	case "high":
		p += 25
		why = append(why, "priorité haute")
	case "low":
		p -= 15
	}
	if len(t.Goals) > 0 {
		p += 10
	} else if t.Meta {
		p += 5
	}
	return p, why
}

// Next is the best-scored open todo (« Prochaine tâche »), with why; false when there is none.
func (p *Planner) Next() (Todo, []string, bool) {
	type scored struct {
		t   Todo
		p   int
		why []string
	}
	var all []scored
	for _, t := range p.Todos {
		s, why := Score(t, p.Today)
		all = append(all, scored{t, s, why})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].p > all[j].p })
	if len(all) == 0 {
		return Todo{}, nil, false
	}
	return all[0].t, all[0].why, true
}
