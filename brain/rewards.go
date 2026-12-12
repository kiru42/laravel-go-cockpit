package brain

import (
	"context"
	"errors"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
)

// ---------- lists (resources/lists) ----------

const (
	ListsDir  = "resources/lists"
	PointsLog = "resources/lists/Points Log.md"
)

// ListItem is one line of a never-ending list.
type ListItem struct {
	N       int    `json:"n"`
	Text    string `json:"text"`
	Done    bool   `json:"done"`
	Cost    *int   `json:"cost"`
	Karma   *int   `json:"karma"`
	Horizon string `json:"horizon"`
	Price   *int   `json:"price"`
}

// List is a file of resources/lists; Rewards when its frontmatter says `rewards: true`.
type List struct {
	Name    string     `json:"name"`
	File    string     `json:"file"`
	Rewards bool       `json:"rewards"`
	Items   []ListItem `json:"items"`
}

var (
	listItemRe    = regexp.MustCompile(`^[-*] \[( |x|X)\] (.*?)(?:\s*\[done:: (\d{4}-\d{2}-\d{2})\])?$`)
	listBoxRe     = regexp.MustCompile(`^[-*] \[( |x|X)\] `)
	rewardFieldRe = regexp.MustCompile(`\s*\[(cost|karma|horizon):: *([\d-]+) *\]`)
	horizonRe     = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	rewardsRe     = regexp.MustCompile(`(?im)^rewards:\s*(true|yes)\s*$`)
	euroRe        = regexp.MustCompile(`(?i)(\d[\d\s\x{00a0}\x{202f}.,]*?)\s*(?:€|\bEUR\b)|€\s*(\d[\d\s\x{00a0}\x{202f}.,]*\d|\d)`)
	thousandsRe   = regexp.MustCompile(`^\d{1,3}([.,]\d{3})+$`)
)

func rewardFields(raw string) (text string, cost, karma *int, horizon string) {
	text = rewardFieldRe.ReplaceAllStringFunc(raw, func(m string) string {
		s := rewardFieldRe.FindStringSubmatch(m)
		switch s[1] {
		case "horizon":
			if !horizonRe.MatchString(s[2]) {
				return m
			}
			horizon = s[2]
		default:
			n, err := strconv.Atoi(s[2])
			if err != nil {
				return m
			}
			if s[1] == "cost" {
				cost = &n
			} else {
				karma = &n
			}
		}
		return ""
	})
	return strings.TrimSpace(text), cost, karma, horizon
}

// Euros reads the first amount in euros of a text (« (492€) » → 492).
func Euros(text string) (float64, bool) {
	m := euroRe.FindStringSubmatch(text)
	if m == nil {
		return 0, false
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	s := strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "").Replace(raw)
	if thousandsRe.MatchString(s) {
		s = strings.NewReplacer(".", "", ",", "").Replace(s)
	} else {
		s = strings.Replace(s, ",", ".", 1)
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil
}

// price of a reward item in points: 0 for a karma tier, its [cost::], else 4 points per euro of its text.
func price(it ListItem) *int {
	if it.Karma != nil {
		z := 0
		return &z
	}
	if it.Cost != nil {
		return it.Cost
	}
	if e, ok := Euros(it.Text); ok {
		p := int(math.Round(e * PointsPerEuro))
		return &p
	}
	return nil
}

// Lists reads every list (the Points Log aside), sorted by name.
func (b *Brain) Lists() ([]List, error) {
	entries, err := os.ReadDir(filepath.Join(b.Root, ListsDir))
	if errors.Is(err, fs.ErrNotExist) {
		return []List{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []List{}
	for _, e := range entries {
		file := ListsDir + "/" + e.Name()
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || file == PointsLog {
			continue
		}
		src, err := os.ReadFile(filepath.Join(b.Root, file))
		if err != nil {
			continue
		}
		out = append(out, parseList(file, string(src)))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func parseList(file, src string) List {
	meta, body := frontmatter(src)
	l := List{Name: firstOf(heading(body), strings.TrimSuffix(path.Base(file), ".md")), File: file,
		Rewards: rewardsRe.MatchString("rewards: " + meta["rewards"]), Items: []ListItem{}}
	n := 0
	for _, line := range strings.Split(src, "\n") {
		m := listItemRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text, cost, karma, horizon := rewardFields(m[2])
		it := ListItem{N: n, Text: text, Done: m[1] != " ", Cost: cost, Karma: karma, Horizon: horizon}
		it.Price = price(it)
		l.Items = append(l.Items, it)
		n++
	}
	return l
}

var listTextRe = regexp.MustCompile(`\[[\w-]+:: [^\]]*\]`)

// ListOp is one change to a list: add an item, tick or untick one, move one to another place.
type ListOp struct {
	Action string // add, toggle, move
	Text   string
	N      int
	To     int
	Item   string // the item's text as the page saw it (refused when it changed)
}

// ChangeList applies one list operation (`modules/lists` listOp) and commits it: `done: lists: cockpit list "…"`.
func (b *Brain) ChangeList(ctx context.Context, file string, op ListOp, today date.Date) (Commit, error) {
	if path.Dir(file) != ListsDir || !strings.HasSuffix(file, ".md") || file == PointsLog {
		return Commit{}, ErrInvalid
	}
	return b.Apply(ctx, func(tx *Tx) (Change, error) { return changeList(tx, file, op, today) })
}

func changeList(tx *Tx, file string, op ListOp, today date.Date) (Change, error) {
	{
		if !tx.Exists(file) {
			return Change{}, ErrNotFound
		}
		src, err := tx.Read(file)
		if err != nil {
			return Change{}, err
		}
		lines := strings.Split(src, "\n")
		var idx []int
		for i, l := range lines {
			if listBoxRe.MatchString(l) {
				idx = append(idx, i)
			}
		}
		at := func(n int) (int, error) {
			if n < 0 || n >= len(idx) {
				return 0, ErrStale
			}
			m := listItemRe.FindStringSubmatch(lines[idx[n]])
			if m == nil {
				return 0, ErrBadInput
			}
			if text, _, _, _ := rewardFields(m[2]); op.Item != text {
				return 0, ErrStale
			}
			return idx[n], nil
		}
		var label string
		switch op.Action {
		case "add":
			text := strings.Join(strings.Fields(strings.NewReplacer("[", "", "]", "").Replace(listTextRe.ReplaceAllString(op.Text, " "))), " ")
			if text == "" || len([]rune(text)) > 200 {
				return Change{}, ErrBadInput
			}
			pos := len(lines)
			if len(lines) > 0 && lines[len(lines)-1] == "" {
				pos--
			}
			if len(idx) > 0 {
				pos = blockEnd(lines, idx[len(idx)-1])
			}
			lines = append(lines[:pos], append([]string{"- [ ] " + text}, lines[pos:]...)...)
			label = "add " + text
		case "toggle":
			j, err := at(op.N)
			if err != nil {
				return Change{}, err
			}
			done := !regexp.MustCompile(`^[-*] \[(x|X)\]`).MatchString(lines[j])
			bullet := lines[j][:1]
			text := strings.TrimRight(regexp.MustCompile(`\s*\[done:: [^\]]*\]$`).ReplaceAllString(listBoxRe.ReplaceAllString(lines[j], ""), ""), " ")
			if done {
				lines[j] = bullet + " [x] " + text + " [done:: " + today.String() + "]"
				label = "tick " + op.Item
			} else {
				lines[j] = bullet + " [ ] " + text
				label = "untick " + op.Item
			}
		case "move":
			if _, err := at(op.N); err != nil {
				return Change{}, err
			}
			if op.To < 0 || op.To >= len(idx) || op.To == op.N {
				return Change{}, ErrBadInput
			}
			start := idx[op.N]
			end := blockEnd(lines, start)
			block := append([]string{}, lines[start:end]...)
			lines = append(lines[:start], lines[end:]...)
			var rest []int
			for i, l := range lines {
				if listBoxRe.MatchString(l) {
					rest = append(rest, i)
				}
			}
			pos := 0
			if op.N < op.To {
				pos = blockEnd(lines, rest[op.To-1])
			} else {
				pos = rest[op.To]
			}
			lines = append(lines[:pos], append(block, lines[pos:]...)...)
			label = "move " + op.Item + " to " + strconv.Itoa(op.To+1)
		default:
			return Change{}, ErrBadInput
		}
		return Change{Files: []string{file}, Project: "lists", Action: "list", Summary: label}, tx.Write(file, strings.Join(lines, "\n"))
	}
}

// ---------- points and rewards ----------

const (
	PointsPerEuro = 4
	dailyCap      = 150
)

// TodoPoints: 10, +5 per full 30 min of estimate (max +20), +5 with a goal and not meta.
func TodoPoints(est string, goals []string, meta bool) int {
	p := 10 + min(20, EstMin(est)/30*5)
	if len(goals) > 0 && !meta {
		p += 5
	}
	return p
}

// Earning is points earned one day by one thing done.
type Earning struct {
	Date string `json:"date"`
	Kind string `json:"kind"`
	Text string `json:"text"`
	Pts  int    `json:"pts"`

	private bool
}

// PointsEntry is a line of the Points Log: a redemption (-N) or a bonus (+N).
type PointsEntry struct {
	Date string `json:"date"`
	Pts  int    `json:"pts"`
	List string `json:"list"`
	Item string `json:"item"`
}

var (
	pointsLogRe = regexp.MustCompile(`^- (\d{4}-\d{2}-\d{2}) · ([+-]?\d+) · (.+?) · (.+)$`)
	focusRowRe  = regexp.MustCompile(`^\|\s*(\d{4}-\d{2}-\d{2})\s*\|[^|]*\|[^|]*\|([^|]*)\|`)
	archivedRe  = map[string]bool{"Roadmap.md": true, "Done.md": true, "Backlog.md": true}
)

// Earnings are every point the brain earned: done todos (Roadmaps, Done.md, archives), routine check-ins (skips
// earn nothing), focus sessions. Read over the whole brain, private parts included (points are a total; the private
// texts never leave this function's callers unless shown).
func (b *Brain) Earnings() ([]Earning, []PointsEntry, error) {
	var out []Earning
	seen := map[string]bool{}
	addTodos := func(file string) {
		src, err := os.ReadFile(filepath.Join(b.Root, file))
		if err != nil {
			return
		}
		for _, raw := range strings.Split(string(src), "\n") {
			l, ok := ParseLine(raw)
			if !ok || l.Indent != "" || l.Every != "" || !l.Done || l.DoneOn == "" {
				continue
			}
			out = append(out, Earning{Date: l.DoneOn, Kind: "todo", Text: l.Text, Pts: TodoPoints(l.Est, l.Goals, l.Meta), private: IsPrivate(file)})
		}
	}
	for _, root := range []string{"projects", "areas"} {
		_ = filepath.WalkDir(filepath.Join(b.Root, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "files" {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "About.md")); err != nil {
				return nil
			}
			rel := b.rel(p)
			addTodos(rel + "/Roadmap.md")
			addTodos(rel + "/Done.md")
			if log, err := os.ReadFile(filepath.Join(p, "Routine Log.md")); err == nil {
				for _, e := range parseLog(string(log)) {
					key := e.date + "\x00" + e.key
					if e.skip || seen[key] {
						continue
					}
					seen[key] = true
					out = append(out, Earning{Date: e.date, Kind: "checkin", Text: e.key, Pts: 5, private: IsPrivate(rel)})
				}
			}
			return nil
		})
	}
	_ = filepath.WalkDir(filepath.Join(b.Root, "archives"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && archivedRe[d.Name()] {
			addTodos(b.rel(p))
		}
		return nil
	})
	if focus, err := os.ReadFile(filepath.Join(b.Root, "areas/work-life-balance/Focus Log.md")); err == nil {
		for _, l := range strings.Split(string(focus), "\n") {
			if m := focusRowRe.FindStringSubmatch(l); m != nil {
				out = append(out, Earning{Date: m[1], Kind: "focus", Text: strings.TrimSpace(m[2]), Pts: 2})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date > out[j].Date })

	var log []PointsEntry
	if src, err := os.ReadFile(filepath.Join(b.Root, PointsLog)); err == nil {
		for _, l := range strings.Split(string(src), "\n") {
			if m := pointsLogRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				n, _ := strconv.Atoi(m[2])
				log = append(log, PointsEntry{Date: m[1], Pts: n, List: strings.TrimSpace(m[3]), Item: strings.TrimSpace(m[4])})
			}
		}
	}
	return out, log, nil
}

// Earned is everything earned up to the end of day (each day capped at 150): Karma, which never decreases.
func Earned(list []Earning, day date.Date) int {
	per := map[string]int{}
	for _, e := range list {
		if e.Date <= day.String() {
			per[e.Date] += e.Pts
		}
	}
	n := 0
	for _, p := range per {
		n += min(dailyCap, p)
	}
	return n
}

// Wallet is the « Récompenses » header: the balance (earned minus spent), Karma, the last 30 days' pace.
type Wallet struct {
	Balance int       `json:"balance"`
	Karma   int       `json:"karma"`
	Today   int       `json:"today"`
	Last30  int       `json:"last30"`
	Recent  []Earning `json:"recent"`
}

// Wallet computes the balance and Karma on today.
func (b *Brain) Wallet(today date.Date) (Wallet, error) {
	list, log, err := b.Earnings()
	if err != nil {
		return Wallet{}, err
	}
	w := Wallet{Karma: Earned(list, today), Recent: []Earning{}}
	w.Balance = w.Karma
	for _, e := range log {
		w.Balance += e.Pts
	}
	w.Today = w.Karma - Earned(list, today.AddDays(-1))
	w.Last30 = Earned(list, today.AddDays(-1)) - Earned(list, today.AddDays(-31))
	from := today.AddDays(-6).String()
	for _, e := range list {
		if e.Date >= from && e.Date <= today.String() && (b.ShowPrivate || !e.private) {
			w.Recent = append(w.Recent, e)
		}
	}
	return w, nil
}

// ---------- goals (areas/life-goals/Annual Goals.md) ----------

const GoalsFile = "areas/life-goals/Annual Goals.md"

// goalWindowStart is the start of the rolling annual window: a count goal's plan line starts there.
var goalWindowStart = date.Date{Year: 2026, Month: time.November, Day: 8}

// Goal is a row of Annual Goals.md, with what the brain says of it.
type Goal struct {
	ID       string `json:"id"`
	Pillar   string `json:"pillar"`
	Title    string `json:"title"`
	Measure  string `json:"measure"`
	Deadline string `json:"deadline"`
	Proposed bool   `json:"proposed"`
	Paused   bool   `json:"paused"`
	Done     int    `json:"done"`
	Open     int    `json:"open"`
	// Progress of a count measure (« 2/5 → »), and where it stands on its plan.
	Current int    `json:"current"`
	Target  int    `json:"target"`
	Pct     int    `json:"pct"`
	State   string `json:"state"`
	Label   string `json:"label"`
}

var (
	goalHeadRe  = regexp.MustCompile(`^## (.+)$`)
	goalRowRe   = regexp.MustCompile(`^\|\s*([A-Z]{1,4}-\d+)\s*\|([^|]*)\|([^|]*)\|([^|]*)\|`)
	countRe     = regexp.MustCompile(`(\d+)\s*/\s*(\d+)\s*→`)
	deadlineRe  = regexp.MustCompile(`(\d{4}-\d{2}(?:-\d{2})?)`)
	pausedRe    = regexp.MustCompile(`(?i)paused|⏸`)
	proposedRe  = regexp.MustCompile(`(?i)\s*\(proposed.*?\)\s*`)
	pillarCutRe = regexp.MustCompile(` — | - `)
)

// Goals reads the goals by pillar, with their tagged todos and, for a count measure, their pace (`goalDrift`).
func (b *Brain) Goals(today date.Date) ([]Goal, error) {
	src, err := os.ReadFile(filepath.Join(b.Root, GoalsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return []Goal{}, nil
	}
	if err != nil {
		return nil, err
	}
	done, open := map[string]int{}, map[string]int{}
	_ = b.walkFolders(func(rel string) error {
		text, err := os.ReadFile(filepath.Join(b.Root, rel, "Roadmap.md"))
		if err != nil {
			return nil
		}
		for _, raw := range strings.Split(string(text), "\n") {
			l, ok := ParseLine(raw)
			if !ok || l.Indent != "" || l.Every != "" {
				continue
			}
			for _, g := range l.Goals {
				if l.Done {
					done[g]++
				} else {
					open[g]++
				}
			}
		}
		return nil
	})
	clean := func(s string) string { return strings.TrimSpace(strings.NewReplacer("**", "", "`", "").Replace(s)) }
	out := []Goal{}
	pillar, proposed := "", false
	for _, raw := range strings.Split(string(src), "\n") {
		if h := goalHeadRe.FindStringSubmatch(raw); h != nil {
			pillar = strings.TrimSpace(pillarCutRe.Split(proposedRe.ReplaceAllString(h[1], ""), 2)[0])
			proposed = strings.Contains(strings.ToLower(h[1]), "proposed")
			continue
		}
		m := goalRowRe.FindStringSubmatch(raw)
		if m == nil {
			continue
		}
		g := Goal{ID: m[1], Pillar: pillar, Title: clean(m[2]), Measure: clean(m[3]), Deadline: clean(m[4]), Proposed: proposed}
		g.Paused = pausedRe.MatchString(g.Title + " " + g.Deadline)
		g.Done, g.Open = done[g.ID], open[g.ID]
		if c := countRe.FindStringSubmatch(g.Measure); c != nil {
			g.Current, _ = strconv.Atoi(c[1])
			g.Target, _ = strconv.Atoi(c[2])
			if g.Target > 0 {
				g.Pct = min(100, g.Current*100/g.Target)
			}
			g.State, g.Label = countDrift(g, today)
		}
		out = append(out, g)
	}
	return out, nil
}

// countDrift: where a count goal stands against a straight line from the window start to its deadline (±10 %).
func countDrift(g Goal, today date.Date) (string, string) {
	if g.Paused || g.Target == 0 {
		return "", ""
	}
	m := deadlineRe.FindStringSubmatch(g.Deadline)
	if m == nil {
		return "", ""
	}
	dl := m[1]
	if len(dl) == 7 {
		dl += "-28"
	}
	end, err := date.Parse(dl)
	if err != nil || !end.After(goalWindowStart) {
		return "", ""
	}
	span := float64(goalWindowStart.DaysUntil(end))
	exp := math.Max(0, math.Min(1, float64(goalWindowStart.DaysUntil(today))/span))
	act := float64(g.Current) / float64(g.Target)
	expected := int(math.Round(exp * float64(g.Target)))
	switch {
	case act < exp-0.1:
		return "behind", "En retard sur le plan (" + strconv.Itoa(expected) + " attendus)"
	case act > exp+0.1:
		return "ahead", "En avance sur le plan"
	}
	return "ok", "Dans le plan"
}
