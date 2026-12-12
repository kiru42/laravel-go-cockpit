package brain

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/date"
)

// TodoRef names the line a write is about, as the page saw it: `<file>#<line index>` and the line's hash.
type TodoRef struct {
	ID   string
	Hash string
}

// NewTodo is a todo typed in « Nouvelle todo ».
type NewTodo struct {
	Folder string
	Text   string
	Due    string
	Est    string
}

// TodoEdit is the text, due and estimate « Modifier » rewrites; the other fields of the line stay as written.
type TodoEdit struct {
	Text string
	Due  string
	Est  string
}

// timeLogRe: an indented focus-session note under a todo (`  - 2026-12-01 · 25 min · text`).
var timeLogRe = regexp.MustCompile(`^(\s+)- (\d{4}-\d{2}-\d{2}) · (\d+) min · (.+)$`)

type located struct {
	file   string
	lines  []string
	index  int
	line   Line
	folder string
}

// locate finds the line a ref names; when lines moved it falls back to the only line with that hash. ErrStale when
// the line changed since the page read it.
func (b *Brain) locate(tx *Tx, ref TodoRef) (located, error) {
	file, idxText, ok := strings.Cut(ref.ID, "#")
	idx, err := strconv.Atoi(idxText)
	if !ok || err != nil || path.Base(file) != "Roadmap.md" {
		return located{}, ErrInvalid
	}
	folder := path.Dir(file)
	if !b.writableFolder(folder) {
		return located{}, ErrInvalid
	}
	text, err := tx.Read(file)
	if err != nil {
		return located{}, err
	}
	lines := strings.Split(text, "\n")
	index := -1
	if idx >= 0 && idx < len(lines) && HashLine(lines[idx]) == ref.Hash {
		index = idx
	} else {
		for i, l := range lines {
			if HashLine(l) == ref.Hash {
				if index >= 0 {
					index = -1
					break
				}
				index = i
			}
		}
	}
	if index < 0 {
		return located{}, ErrStale
	}
	l, ok := ParseLine(lines[index])
	if !ok {
		return located{}, ErrStale
	}
	return located{file: file, lines: lines, index: index, line: l, folder: folder}, nil
}

// writableFolder: a visible area or project of the brain (an About.md under projects/ or areas/, not private).
func (b *Brain) writableFolder(folder string) bool {
	found := false
	_ = b.walkFolders(func(rel string) error {
		if rel == folder {
			found = true
		}
		return nil
	})
	return found
}

func blockEnd(lines []string, index int) int {
	j := index + 1
	for j < len(lines) && len(lines[j]) > 0 && (lines[j][0] == ' ' || lines[j][0] == '\t') && strings.TrimSpace(lines[j]) != "" {
		j++
	}
	return j
}

func (l located) write(tx *Tx) error {
	return tx.Write(l.file, strings.Join(l.lines, "\n"))
}

func (l located) change(action, summary string, extra ...string) Change {
	return Change{Files: append([]string{l.file}, extra...), Project: path.Base(l.folder), Action: action, Summary: summary}
}

// Tick marks a todo done today (`- [x] … [done:: today]`). A repeating todo leaves its next occurrence right after
// it, with its description and its checklist unticked.
func (b *Brain) Tick(ctx context.Context, ref TodoRef, today date.Date) (Commit, error) {
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		at, err := b.locate(tx, ref)
		if err != nil {
			return Change{}, err
		}
		cur := at.line
		if cur.Every != "" || cur.Done {
			return Change{}, ErrBadInput
		}
		next := cur
		next.Done, next.Doing, next.DoneOn, next.Kept = true, false, today.String(), ""
		at.lines[at.index] = next.Format()
		summary := cur.Text
		if cur.Repeat != "" {
			spawned := nextOccurrence(cur, today)
			end := blockEnd(at.lines, at.index)
			block := []string{spawned.Format()}
			for _, l := range at.lines[at.index+1 : end] {
				if _, ok := ParseLine(l); ok {
					block = append(block, strings.NewReplacer("[x]", "[ ]", "[X]", "[ ]").Replace(l))
				} else if !timeLogRe.MatchString(l) {
					block = append(block, l)
				}
			}
			at.lines = append(at.lines[:end], append(block, at.lines[end:]...)...)
			summary += " (next: " + spawned.Text + ")"
		}
		return at.change("done", summary), at.write(tx)
	})
}

// Postpone moves a todo to day (the owner's rule): a planned todo moves its do-date, else its due moves;
// a todo with neither gets a do-date, never an invented deadline; a repeating todo always moves its do-date. A todo
// in progress moved past today goes back to the backlog.
func (b *Brain) Postpone(ctx context.Context, ref TodoRef, day string, today date.Date) (Commit, error) {
	d, ok := ValidDay(day)
	if !ok || d.Before(today) {
		return Commit{}, ErrBadInput
	}
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		at, err := b.locate(tx, ref)
		if err != nil {
			return Change{}, err
		}
		l := at.line
		if l.Every != "" || l.Done {
			return Change{}, ErrBadInput
		}
		if l.Plan != "" || l.Due == "" || l.Repeat != "" {
			l.Plan = day
		} else {
			l.Due = day
		}
		if l.Doing && d.After(today) {
			l.Doing = false
		}
		at.lines[at.index] = l.Format()
		return at.change("edit", l.Text+" → "+day), at.write(tx)
	})
}

// EditTodo rewrites a todo's text, due and estimate.
func (b *Brain) EditTodo(ctx context.Context, ref TodoRef, e TodoEdit) (Commit, error) {
	text := strings.Join(strings.Fields(e.Text), " ")
	due, err := NormalizeDue(e.Due)
	if err != nil {
		return Commit{}, err
	}
	est, err := NormalizeEst(e.Est)
	if err != nil || text == "" {
		return Commit{}, ErrBadInput
	}
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		at, err := b.locate(tx, ref)
		if err != nil {
			return Change{}, err
		}
		l := at.line
		if l.Every != "" {
			return Change{}, ErrBadInput
		}
		l.Text, l.Due, l.Est = text, due, est
		at.lines[at.index] = l.Format()
		return at.change("edit", l.Text), at.write(tx)
	})
}

// AddTodo writes a new todo after the last top-level todo of the folder's Roadmap.md (created when missing).
func (b *Brain) AddTodo(ctx context.Context, n NewTodo) (Commit, error) {
	text := strings.Join(strings.Fields(strings.NewReplacer("[", "(", "]", ")").Replace(n.Text)), " ")
	due, err := NormalizeDue(n.Due)
	if err != nil {
		return Commit{}, err
	}
	est, err := NormalizeEst(n.Est)
	if err != nil || text == "" || !b.writableFolder(n.Folder) {
		return Commit{}, ErrBadInput
	}
	line := Line{Text: text, Due: due, Est: est}.Format()
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		file := n.Folder + "/Roadmap.md"
		change := Change{Files: []string{file}, Project: path.Base(n.Folder), Action: "add", Summary: text}
		if !tx.Exists(file) {
			return change, tx.Write(file, fmt.Sprintf("# Roadmap\n\n%s\n", line))
		}
		current, err := tx.Read(file)
		if err != nil {
			return Change{}, err
		}
		lines := strings.Split(current, "\n")
		last := -1
		for i, l := range lines {
			if t, ok := ParseLine(l); ok && t.Indent == "" {
				last = i
			}
		}
		if last >= 0 {
			end := blockEnd(lines, last)
			lines = append(lines[:end], append([]string{line}, lines[end:]...)...)
		} else {
			for len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			lines = append(lines, "", line, "")
		}
		return change, tx.Write(file, strings.Join(lines, "\n"))
	})
}

// TodoText is the text of the todo a ref names, for the page's message ("" when it is not found).
func (b *Brain) TodoText(ref TodoRef) string {
	tx := &Tx{root: b.Root, before: map[string][]byte{}}
	at, err := b.locate(tx, ref)
	if err != nil {
		return ""
	}
	return at.line.Text
}

// Move is one quick choice of « Reporter à… ».
type Move struct {
	Label string `json:"label"`
	Day   string `json:"day"`
	Short string `json:"short"`
}

// Moves are the quick days « Reporter à… » offers: tomorrow, next Monday, the end of the week (the
// coming Sunday; on a Sunday the next one), a day already offered left out.
func Moves(today date.Date) []Move {
	toSunday := (7 - int(today.Weekday())) % 7
	weekEnd := today.AddDays(toSunday)
	if toSunday == 0 {
		weekEnd = today.AddDays(7)
	}
	all := []Move{
		{Label: "Demain", Day: today.AddDays(1).String()},
		{Label: "Lundi prochain", Day: today.AddDays(toSunday + 1).String()},
		{Label: "Fin de semaine", Day: weekEnd.String()},
	}
	seen := map[string]bool{}
	var out []Move
	for _, m := range all {
		if !seen[m.Day] {
			seen[m.Day] = true
			m.Short = DueLabel(m.Day, today)
			out = append(out, m)
		}
	}
	return out
}
