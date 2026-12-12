package brain

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
)

// TriageDays: a todo whose line has not changed for this many days (and not kept since) goes to « À trier »;
// TriageMax: the oldest ones only.
const (
	TriageDays = 30
	TriageMax  = 10
)

// Stale is an open todo of « À trier ».
type Stale struct {
	Todo
	Since string `json:"since"`
	Days  int    `json:"days"`
}

// Triage is « À trier »: the oldest stale todos and how many there are.
type Triage struct {
	Items []Stale `json:"items"`
	Total int     `json:"total"`
}

// LineIssue is a hand-written value the cockpit cannot read, in plain French.
type LineIssue struct {
	Text    string `json:"text"`
	Folder  string `json:"folder"`
	ID      string `json:"id"`
	Problem string `json:"problem"`
}

// Review is the « Revue » page.
type Review struct {
	Triage Triage      `json:"triage"`
	Issues []LineIssue `json:"issues"`
}

func readablePart(v string, anytime bool) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	if p, ok := partNames[v]; ok {
		return anytime || p != "anytime"
	}
	if m := timeRe.FindStringSubmatch(v); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi("0" + m[2])
		return h < 24 && mi < 60
	}
	return false
}

// lineDates is the commit day (Paris) of every line of a brain file (git blame); lines not committed yet are today.
func (b *Brain) lineDates(ctx context.Context, rel string) []string {
	out, err := b.git(ctx, "blame", "--line-porcelain", "--", rel)
	if err != nil {
		return nil
	}
	var dates []string
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(l, "committer-time "); ok {
			sec, _ := strconv.ParseInt(v, 10, 64)
			dates = append(dates, time.Unix(sec, 0).In(paris).Format(time.DateOnly))
		}
	}
	return dates
}

// Review reads « À trier » (open todos whose line is 30+ days old, by its commit day or its `[kept::]` day) and the
// brain lines to fix (an unreadable `slot`/`when`, an unknown goal), private parts excluded unless shown.
func (b *Brain) Review(ctx context.Context, today date.Date) (Review, error) {
	goals, err := b.Goals(today)
	if err != nil {
		return Review{}, err
	}
	known := map[string]bool{}
	for _, g := range goals {
		known[strings.ToUpper(g.ID)] = true
	}
	rv := Review{Triage: Triage{Items: []Stale{}}, Issues: []LineIssue{}}
	var stale []Stale
	err = b.walkFolders(func(rel string) error {
		file := rel + "/Roadmap.md"
		src, err := os.ReadFile(filepath.Join(b.Root, file))
		if err != nil {
			return nil
		}
		folder, err := b.folder(rel)
		if err != nil {
			return err
		}
		var dates []string
		for i, raw := range strings.Split(string(src), "\n") {
			l, ok := ParseLine(raw)
			if !ok || l.Indent != "" || l.Done {
				continue
			}
			id := fmt.Sprintf("%s#%d", file, i)
			issue := func(problem string) {
				rv.Issues = append(rv.Issues, LineIssue{Text: l.Text, Folder: folder.Title, ID: id, Problem: problem})
			}
			if l.Every == "" && l.Slot != "" && !readablePart(l.Slot, false) {
				issue("moment de la journée illisible : " + l.Slot)
			}
			if l.Every != "" && l.When != "" && !readablePart(l.When, true) {
				issue("moment de la journée illisible : " + l.When)
			}
			var unknown []string
			for _, g := range l.Goals {
				if !known[g] {
					unknown = append(unknown, g)
				}
			}
			if len(unknown) > 0 && len(known) > 0 {
				issue("objectif inconnu : " + strings.Join(unknown, ", "))
			}
			t, ok := ParseTodo(raw)
			if !ok {
				continue
			}
			if dates == nil {
				dates = b.lineDates(ctx, file)
			}
			last := l.Kept
			if i < len(dates) && dates[i] > last {
				last = dates[i]
			}
			d, ok := ValidDay(last)
			if !ok {
				continue
			}
			if days := daysBetween(d, today); days >= TriageDays {
				t.Folder, t.FolderTitle, t.File = rel, folder.Title, file
				t.ID, t.Hash = id, HashLine(raw)
				stale = append(stale, Stale{Todo: t, Since: last, Days: days})
			}
		}
		return nil
	})
	sort.SliceStable(stale, func(i, j int) bool {
		if stale[i].Since != stale[j].Since {
			return stale[i].Since < stale[j].Since
		}
		return stale[i].Text < stale[j].Text
	})
	rv.Triage.Total = len(stale)
	if len(stale) > TriageMax {
		stale = stale[:TriageMax]
	}
	if stale != nil {
		rv.Triage.Items = stale
	}
	return rv, err
}

func daysBetween(from, to date.Date) int {
	a := time.Date(from.Year, from.Month, from.Day, 12, 0, 0, 0, time.UTC)
	z := time.Date(to.Year, to.Month, to.Day, 12, 0, 0, 0, time.UTC)
	return int(z.Sub(a).Hours() / 24)
}
