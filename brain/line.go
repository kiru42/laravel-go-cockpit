package brain

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
)

// Line is one checkbox line of a Roadmap as the TS cockpit reads and writes it (`apps/server/src/modules/tasks/line.ts`).
// Fields the cockpit does not know stay in Text, as written.
type Line struct {
	Indent    string
	Text      string
	Done      bool
	Doing     bool
	Goals     []string
	Due       string
	DoneOn    string
	Every     string
	Meta      bool
	Est       string
	Short     string
	Repeat    string
	Spent     string
	Planned   string
	Plan      string
	Slot      string
	When      string
	Prio      string
	Countdown bool
	Kept      string
	Link      string
}

var (
	lineRe  = regexp.MustCompile(`^(\s*)[-*] \[( |x|X)\] (.*)$`)
	knownRe = regexp.MustCompile(`\s*\[(goal|due|status|done|every|meta|est|short|repeat|spent|planned|plan|slot|when|prio|countdown|kept|link):: ([^\]]*)\]`)
	trueRe  = regexp.MustCompile(`(?i)^(true|yes|1)$`)
)

// ParseLine reads a checkbox line (false: not one).
func ParseLine(raw string) (Line, bool) {
	m := lineRe.FindStringSubmatch(strings.TrimRight(raw, "\r"))
	if m == nil {
		return Line{}, false
	}
	f := map[string]string{}
	text := knownRe.ReplaceAllStringFunc(m[3], func(s string) string {
		sub := knownRe.FindStringSubmatch(s)
		f[sub[1]] = strings.TrimSpace(sub[2])
		return ""
	})
	l := Line{
		Indent: m[1], Text: strings.TrimSpace(text), Done: m[2] != " ",
		Due: f["due"], DoneOn: f["done"], Every: f["every"], Meta: trueRe.MatchString(f["meta"]),
		Est: f["est"], Short: f["short"], Repeat: f["repeat"], Spent: f["spent"], Planned: f["planned"],
		Plan: f["plan"], Slot: f["slot"], When: f["when"], Prio: f["prio"],
		Countdown: trueRe.MatchString(f["countdown"]), Kept: f["kept"], Link: f["link"],
	}
	l.Doing = !l.Done && f["status"] == "doing"
	for _, g := range strings.FieldsFunc(f["goal"], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		l.Goals = append(l.Goals, strings.ToUpper(g))
	}
	if l.Every != "" {
		l.Done, l.Doing, l.DoneOn, l.Repeat, l.Plan, l.Slot, l.Kept = false, false, "", "", "", "", ""
	}
	return l, true
}

// Format writes a line back in the cockpit's field order (goal, due, prio, repeat, countdown, est, spent, planned,
// plan, slot, short, status, meta, link, kept, done); a done todo drops what only an open one needs.
func (l Line) Format() string {
	text := strings.Join(strings.Fields(l.Text), " ")
	var b strings.Builder
	add := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&b, " [%s:: %s]", k, v)
		}
	}
	goals := strings.Join(l.Goals, ", ")
	if l.Every != "" {
		fmt.Fprintf(&b, "%s- [ ] %s", l.Indent, text)
		add("goal", goals)
		add("every", l.Every)
		add("when", l.When)
		add("est", l.Est)
		add("short", l.Short)
		if l.Meta {
			add("meta", "true")
		}
		add("link", l.Link)
		return b.String()
	}
	box := " "
	if l.Done {
		box = "x"
	}
	open := func(v string) string {
		if l.Done {
			return ""
		}
		return v
	}
	fmt.Fprintf(&b, "%s- [%s] %s", l.Indent, box, text)
	add("goal", goals)
	add("due", l.Due)
	add("prio", l.Prio)
	add("repeat", open(l.Repeat))
	if l.Countdown {
		add("countdown", open("true"))
	}
	add("est", l.Est)
	add("spent", l.Spent)
	add("planned", open(l.Planned))
	add("plan", open(l.Plan))
	if l.Plan != "" {
		add("slot", open(l.Slot))
	}
	add("short", l.Short)
	if l.Doing && !l.Done {
		add("status", "doing")
	}
	if l.Meta {
		add("meta", "true")
	}
	add("link", l.Link)
	add("kept", open(l.Kept))
	if l.Done {
		add("done", l.DoneOn)
	}
	return b.String()
}

// HashLine identifies a line's exact text: a write names the line it saw, and is refused when it changed.
func HashLine(raw string) string {
	sum := sha1.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])[:12]
}

var (
	dayRe  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	estIn  = regexp.MustCompile(`^(\d{1,2}h(\d{1,2})?|\d{1,3}m|\d{1,2}h\d{1,2}m)$`)
	dateIn = regexp.MustCompile(`\b\d{4}-\d{2}(?:-\d{2})?\b`)
)

// ValidDay reads a real YYYY-MM-DD.
func ValidDay(s string) (date.Date, bool) {
	if !dayRe.MatchString(s) {
		return date.Date{}, false
	}
	d, err := date.Parse(s)
	return d, err == nil
}

// NormalizeDue checks a due (YYYY-MM-DD, YYYY-MM, YYYY-Qn, YYYY); "" stays "".
func NormalizeDue(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if _, _, ok := Period(s); !ok {
		return "", fmt.Errorf("%w: due %q", ErrBadInput, s)
	}
	return s, nil
}

// NormalizeEst checks an estimate (45m, 1h, 1h30, « 45 min »); "" stays "".
func NormalizeEst(s string) (string, error) {
	e := strings.ToLower(strings.Join(strings.Fields(s), ""))
	if strings.HasSuffix(e, "min") {
		e = strings.TrimSuffix(e, "in")
	}
	if e == "" {
		return "", nil
	}
	if !estIn.MatchString(e) {
		return "", fmt.Errorf("%w: est %q", ErrBadInput, s)
	}
	return e, nil
}

// shiftDate moves a due or a date in a repeating todo's text by one period (`line.ts` shiftDate).
func shiftDate(s, repeat string) string {
	days := 0
	switch {
	case repeat == "daily":
		days = 1
	case repeat == "weekly":
		days = 7
	case strings.HasSuffix(repeat, "d"):
		days, _ = strconv.Atoi(strings.TrimSuffix(repeat, "d"))
	}
	months := map[string]int{"monthly": 1, "quarterly": 3, "yearly": 12}[repeat]
	if d, ok := ValidDay(s); ok {
		if days > 0 {
			return d.AddDays(days).String()
		}
		y, m, dd := addMonths(d.Year, int(d.Month), d.Day, months)
		return fmt.Sprintf("%d-%02d-%02d", y, m, dd)
	}
	if mm := regexp.MustCompile(`^(\d{4})-(\d{2})$`).FindStringSubmatch(s); mm != nil {
		y, _ := strconv.Atoi(mm[1])
		mo, _ := strconv.Atoi(mm[2])
		n := months
		if n == 0 {
			n = max(1, (days+15)/30)
		}
		y, mo, _ = addMonths(y, mo, 0, n)
		return fmt.Sprintf("%d-%02d", y, mo)
	}
	if mm := regexp.MustCompile(`^(\d{4})-Q([1-4])$`).FindStringSubmatch(s); mm != nil {
		y, _ := strconv.Atoi(mm[1])
		q, _ := strconv.Atoi(mm[2])
		n := months
		if n == 0 {
			n = 3
		}
		t := y*4 + q - 1 + max(1, (n+1)/3)
		return fmt.Sprintf("%d-Q%d", t/4, t%4+1)
	}
	if y, err := strconv.Atoi(s); err == nil && len(s) == 4 {
		return strconv.Itoa(y + 1)
	}
	return s
}

func addMonths(y, m, d, n int) (int, int, int) {
	t := y*12 + m - 1 + n
	ny, nm := t/12, t%12+1
	if d == 0 {
		return ny, nm, 0
	}
	last := lastDay(ny, nm)
	if d == lastDay(y, m) {
		return ny, nm, last
	}
	return ny, nm, min(d, last)
}

func lastDay(y, m int) int {
	return time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// nextOccurrence is the todo a repeating one leaves behind when ticked: due and every date in its text shifted.
func nextOccurrence(l Line, today date.Date) Line {
	due := l.Due
	if due == "" {
		due = today.String()
	}
	n := l
	n.Due = shiftDate(due, l.Repeat)
	n.Text = dateIn.ReplaceAllStringFunc(l.Text, func(d string) string { return shiftDate(d, l.Repeat) })
	n.Done, n.Doing, n.DoneOn, n.Spent, n.Planned, n.Plan, n.Slot, n.Kept = false, false, "", "", "", "", "", ""
	return n
}
