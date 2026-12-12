package brain

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/date"
)

// Routine is a recurring habit (`- [ ] Text [every:: …]`) with how it stands today (`@cockpit/core/routines`).
type Routine struct {
	ID          string    `json:"id"`
	Hash        string    `json:"hash"`
	Text        string    `json:"text"`
	Name        string    `json:"name"`
	Every       string    `json:"-"`
	Cadence     string    `json:"cadence"`
	Part        string    `json:"part"`
	EstLabel    string    `json:"estLabel"`
	Folder      string    `json:"folder"`
	FolderTitle string    `json:"folderTitle"`
	DueToday    bool      `json:"dueToday"`
	DoneToday   bool      `json:"doneToday"`
	Skipped     bool      `json:"skipped"`
	Streak      int       `json:"streak"`
	Unit        string    `json:"unit"`
	Grace       bool      `json:"grace"`
	Progress    *Progress `json:"progress"`

	dates, skips []string
	est          string
}

type Progress struct {
	Count  int `json:"count"`
	Target int `json:"target"`
}

// Parts of the day a routine's `[when::]` names, in page order.
var Parts = []string{"morning", "afternoon", "evening", "anytime"}

var partNames = map[string]string{
	"morning": "morning", "matin": "morning",
	"afternoon": "afternoon", "après-midi": "afternoon", "apres-midi": "afternoon", "midi": "afternoon",
	"evening": "evening", "soir": "evening",
	"anytime": "anytime", "n'importe quand": "anytime",
}

var timeRe = regexp.MustCompile(`^(\d{1,2})(?:[:h](\d{2})?)?$`)

// PartOf reads `[when::]` as the cockpit does: English or French names, or a time (20:00 = evening); nothing or
// unreadable = anytime.
func PartOf(when string) string {
	v := strings.ToLower(strings.TrimSpace(when))
	if p, ok := partNames[v]; ok {
		return p
	}
	if m := timeRe.FindStringSubmatch(v); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi("0" + m[2])
		if h < 24 && mi < 60 {
			switch {
			case h < 12:
				return "morning"
			case h < 18:
				return "afternoon"
			default:
				return "evening"
			}
		}
	}
	return "anytime"
}

var dows = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
var dowFR = map[string]string{"mon": "lun", "tue": "mar", "wed": "mer", "thu": "jeu", "fri": "ven", "sat": "sam", "sun": "dim"}
var dayFR = map[string]string{"mon": "lundi", "tue": "mardi", "wed": "mercredi", "thu": "jeudi", "fri": "vendredi", "sat": "samedi", "sun": "dimanche"}

type cadence struct {
	kind  string // sched, perweek, interval
	days  map[string]bool
	n     int
	label string
}

var (
	perWeekRe  = regexp.MustCompile(`^(\d)/week$`)
	intervalRe = regexp.MustCompile(`^(\d{1,2})d$`)
)

func parseEvery(every string) cadence {
	e := strings.ToLower(strings.TrimSpace(every))
	all := map[string]bool{}
	for _, d := range dows {
		all[d] = true
	}
	switch {
	case e == "day":
		return cadence{kind: "sched", days: all, label: "tous les jours"}
	case e == "weekdays":
		return cadence{kind: "sched", days: map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true}, label: "en semaine"}
	}
	if m := perWeekRe.FindStringSubmatch(e); m != nil {
		n, _ := strconv.Atoi(m[1])
		return cadence{kind: "perweek", n: n, label: m[1] + "×/semaine"}
	}
	if m := intervalRe.FindStringSubmatch(e); m != nil {
		n, _ := strconv.Atoi(m[1])
		label := fmt.Sprintf("tous les %d jours", n)
		if n == 2 {
			label = "un jour sur deux"
		}
		return cadence{kind: "interval", n: n, label: label}
	}
	days := map[string]bool{}
	var names []string
	for _, d := range strings.Split(e, ",") {
		if dowFR[d] != "" {
			days[d] = true
			names = append(names, dowFR[d])
		}
	}
	if len(days) == 1 {
		for d := range days {
			return cadence{kind: "sched", days: days, label: "le " + dayFR[d]}
		}
	}
	if len(days) > 1 {
		return cadence{kind: "sched", days: days, label: strings.Join(names, ", ")}
	}
	return cadence{kind: "sched", days: all, label: e}
}

func dow(d date.Date) string { return dows[d.Weekday()] }

// Status is how a routine stands on today from its check-in days and excused days (both sorted, YYYY-MM-DD): due,
// done, streak (« never miss twice »), progress of a « N per week » since Monday.
func Status(every string, dates, skips []string, today date.Date) Routine {
	p := parseEvery(every)
	done, skip := set(dates), set(skips)
	t := today.String()
	r := Routine{Cadence: p.label, DoneToday: done[t]}
	r.Skipped = skip[t] && !r.DoneToday
	var last string
	for _, d := range dates {
		if d <= t {
			last = d
		}
	}

	switch p.kind {
	case "sched":
		r.DueToday = p.days[dow(today)]
		first := t
		if len(dates) > 0 {
			first = dates[0]
		}
		misses, latestMissed := 0, 0 // 0 unknown, 1 missed, 2 kept
		for i, d := 0, today; i < 800; i, d = i+1, d.AddDays(-1) {
			if !p.days[dow(d)] {
				continue
			}
			k := d.String()
			if done[k] {
				r.Streak++
				misses = 0
				if k != t && latestMissed == 0 {
					latestMissed = 2
				}
			} else if k == t || skip[k] {
				continue
			} else if k < first {
				break
			} else if misses++; misses > 1 {
				break
			} else if latestMissed == 0 {
				latestMissed = 1
			}
		}
		r.Grace = latestMissed == 1 && r.Streak > 0 && !r.DoneToday && !r.Skipped
		r.Unit = "fois"
		if len(p.days) == 7 {
			r.Unit = "j"
		}
		if r.Skipped {
			r.DueToday = false
		}
	case "perweek":
		ws := today.AddDays(-((int(today.Weekday()) + 6) % 7))
		inWeek := func(days []string, w date.Date) int {
			n := 0
			for _, d := range days {
				if d >= w.String() && d < w.AddDays(7).String() {
					n++
				}
			}
			return n
		}
		count := 0
		for _, d := range dates {
			if d >= ws.String() && d <= t {
				count++
			}
		}
		target := max(0, p.n-inWeek(skips, ws))
		r.Progress = &Progress{Count: count, Target: target}
		r.DueToday = count < target && !r.Skipped
		r.Unit = "sem"
		if count >= target {
			r.Streak++
		}
		misses, lastWeekMissed := 0, false
		for w, i := ws.AddDays(-7), 0; i < 120; w, i = w.AddDays(-7), i+1 {
			c, s := inWeek(dates, w), inWeek(skips, w)
			if c >= max(0, p.n-s) && (c > 0 || s > 0) {
				r.Streak++
				misses = 0
			} else if misses++; misses > 1 {
				break
			} else if i == 0 {
				lastWeekMissed = true
			}
		}
		r.Grace = lastWeekMissed && r.Streak > 0 && count < target
	default:
		var both []string
		seen := map[string]bool{}
		for _, d := range append(append([]string{}, dates...), skips...) {
			if d <= t && !seen[d] {
				seen[d] = true
				both = append(both, d)
			}
		}
		sort.Strings(both)
		since := 1 << 30
		if len(both) > 0 {
			ld, _ := date.Parse(both[len(both)-1])
			since = ld.DaysUntil(today)
		}
		r.DueToday = since >= p.n
		r.Unit = "fois"
		if since <= 2*p.n && last != "" {
			r.Streak = 1
			for i := len(both) - 1; i > 0; i-- {
				if both[i] > last {
					continue
				}
				a, _ := date.Parse(both[i-1])
				b, _ := date.Parse(both[i])
				if a.DaysUntil(b) <= 2*p.n {
					if done[both[i-1]] {
						r.Streak++
					}
				} else {
					break
				}
			}
			r.Grace = since > p.n
		}
	}
	return r
}

func set(days []string) map[string]bool {
	m := map[string]bool{}
	for _, d := range days {
		m[d] = true
	}
	return m
}

var logRe = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2}) · (.+)$`)

type logEntry struct {
	date, key string
	skip      bool
}

const routineLogHeader = "# Routine Log\n\nOne line per check-in of a recurring routine (`[every:: …]` in `Roadmap.md`), newest first. Written by the cockpit and by agents: `- YYYY-MM-DD · <routine text>`; a day excused without breaking the streak ends with ` · skip`.\n\n"

func parseLog(text string) []logEntry {
	var out []logEntry
	for _, l := range strings.Split(text, "\n") {
		m := logRe.FindStringSubmatch(strings.TrimRight(l, "\r"))
		if m == nil {
			continue
		}
		raw := strings.TrimSpace(m[2])
		skip := strings.HasSuffix(raw, " · skip")
		out = append(out, logEntry{date: m[1], key: strings.TrimSuffix(raw, " · skip"), skip: skip})
	}
	return out
}

func formatLog(entries []logEntry) string {
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].date != entries[j].date {
			return entries[i].date > entries[j].date
		}
		return entries[i].key < entries[j].key
	})
	var b strings.Builder
	b.WriteString(routineLogHeader)
	for _, e := range entries {
		b.WriteString("- " + e.date + " · " + e.key)
		if e.skip {
			b.WriteString(" · skip")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Routines are the routines of every visible area and project, with their status on today.
func (b *Brain) Routines(today date.Date) ([]Routine, error) {
	var out []Routine
	err := b.walkFolders(func(rel string) error {
		f, err := os.Open(filepath.Join(b.Root, rel, "Roadmap.md"))
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		defer f.Close()
		folder, err := b.folder(rel)
		if err != nil {
			return err
		}
		logText, _ := os.ReadFile(filepath.Join(b.Root, rel, "Routine Log.md"))
		entries := parseLog(string(logText))

		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for i := 0; sc.Scan(); i++ {
			raw := sc.Text()
			l, ok := ParseLine(raw)
			if !ok || l.Every == "" || l.Indent != "" {
				continue
			}
			var dates, skips []string
			for _, e := range entries {
				if e.key == l.Text {
					if e.skip {
						skips = append(skips, e.date)
					} else {
						dates = append(dates, e.date)
					}
				}
			}
			sort.Strings(dates)
			sort.Strings(skips)
			r := Status(l.Every, dates, skips, today)
			r.ID, r.Hash = fmt.Sprintf("%s/Roadmap.md#%d", rel, i), HashLine(raw)
			r.Text, r.Name, r.Every, r.Part = l.Text, firstOf(l.Short, l.Text), l.Every, PartOf(l.When)
			r.EstLabel, r.Folder, r.FolderTitle = EstimateLabel(l.Est), rel, folder.Title
			r.dates, r.skips, r.est = dates, skips, l.Est
			out = append(out, r)
		}
		return sc.Err()
	})
	return out, err
}

// CheckIn writes (done) or removes (not done) today's line of a routine in its folder's `Routine Log.md`
// (`- YYYY-MM-DD · <routine text>`, newest first; the file is created with the cockpit's header when missing).
func (b *Brain) CheckIn(ctx context.Context, ref TodoRef, day date.Date, done bool) (Commit, error) {
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		at, err := b.locate(tx, ref)
		if err != nil {
			return Change{}, err
		}
		if at.line.Every == "" || at.line.Indent != "" {
			return Change{}, ErrBadInput
		}
		file := path.Join(at.folder, "Routine Log.md")
		text, err := tx.Read(file)
		if err != nil {
			return Change{}, err
		}
		var kept []logEntry
		for _, e := range parseLog(text) {
			if !(e.key == at.line.Text && e.date == day.String()) {
				kept = append(kept, e)
			}
		}
		mark, action := "✗", "check-in"
		if done {
			kept = append(kept, logEntry{date: day.String(), key: at.line.Text})
			mark = "✓"
		}
		return Change{
			Files: []string{file}, Project: path.Base(at.folder), Action: action,
			Summary: fmt.Sprintf("%s %s %s", at.line.Text, mark, day),
		}, tx.Write(file, formatLog(kept))
	})
}
