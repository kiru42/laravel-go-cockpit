package brain

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ---------- bookmarks (resources/bookmarks/Bookmarks.md) ----------
//
// Headings `##`…`######` are folders, one `- [Title](url) [pin:: true] [goal:: …] [project:: …] [problem:: …]` line
// per bookmark. A write changes one line; every other line stays byte for byte.

const (
	BookmarksFile    = "resources/bookmarks/Bookmarks.md"
	bookmarkMaxDepth = 5
	bookmarksHeader  = "# Bookmarks\n\nBrowser bookmarks managed from the cockpit's « Favoris » view: headings are folders, one link per line.\n"
	defaultInbox     = "0 INBOX"
	defaultArchive   = "4 ARCHIVE"
)

// Bookmark is one link of Bookmarks.md, numbered in file order.
type Bookmark struct {
	N        int      `json:"n"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Site     string   `json:"site"`
	Folder   []string `json:"folder"`
	Pin      bool     `json:"pin"`
	Goals    []string `json:"goals"`
	Project  string   `json:"project"`
	Problems []int    `json:"problems"`
	line     int
	rest     string
}

// BookmarkFolder is a heading, once per path, in file order.
type BookmarkFolder struct {
	Path  []string `json:"path"`
	line  int
	level int
}

// Bookmarks is what the « Favoris » page reads.
type Bookmarks struct {
	Items   []Bookmark       `json:"items"`
	Folders []BookmarkFolder `json:"folders"`
}

var (
	bmLinkRe    = regexp.MustCompile(`^[-*] \[((?:\\.|[^\]\\])*)\]\(((?:\\.|[^)\\\s])+)\)(.*)$`)
	bmFieldRe   = regexp.MustCompile(`\s*\[(pin|goal|project|problem):: ([^\]]*)\]`)
	bmHeadingRe = regexp.MustCompile(`^(#{2,6})\s+(.+?)\s*$`)
	bmAnyHeadRe = regexp.MustCompile(`^(#{1,6})\s`)
	bmEscapedRe = regexp.MustCompile(`\\(.)`)
	bmInboxRe   = regexp.MustCompile(`(?i)^\d*\s*inbox$`)
	bmArchiveRe = regexp.MustCompile(`(?i)^\d*\s*archives?$`)
	hostRe      = regexp.MustCompile(`(?i)^https?://([^/?#:]+)`)
	schemeRe    = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
	httpRe      = regexp.MustCompile(`(?i)^https?://[^/?#\s]+`)
	bareHostRe  = regexp.MustCompile(`^[\w-]+(\.[\w-]+)+([/?#]\S*)?$`)
	oneLineRe   = regexp.MustCompile(`\s*[\r\n\t]\s*`)
)

// LinkHref is a link as the cockpit opens it: an http(s) URL, a bare host gets https://, anything else "".
func LinkHref(link string) string {
	l := strings.TrimSpace(link)
	switch {
	case l == "" || strings.ContainsAny(l, " \t\r\n"):
		return ""
	case httpRe.MatchString(l):
		return l
	case schemeRe.MatchString(l):
		return ""
	case bareHostRe.MatchString(l):
		return "https://" + l
	}
	return ""
}

// Site is a link's host without « www. ».
func Site(href string) string {
	h := href
	if m := hostRe.FindStringSubmatch(href); m != nil {
		h = m[1]
	}
	return strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(h, "www."), "WWW."))
}

func oneLine(s string) string { return strings.TrimSpace(oneLineRe.ReplaceAllString(s, " ")) }

func problemNumbers(raw string) []int {
	out := []int{}
	for _, p := range strings.Split(raw, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 1 || strings.TrimSpace(p) != strconv.Itoa(n) {
			continue
		}
		seen := false
		for _, o := range out {
			seen = seen || o == n
		}
		if !seen {
			out = append(out, n)
		}
	}
	return out
}

func readBookmarkLine(l string) (Bookmark, bool) {
	m := bmLinkRe.FindStringSubmatch(l)
	if m == nil {
		return Bookmark{}, false
	}
	b := Bookmark{Title: bmEscapedRe.ReplaceAllString(m[1], "$1"), URL: bmEscapedRe.ReplaceAllString(m[2], "$1"), Goals: []string{}, Problems: []int{}}
	for _, f := range bmFieldRe.FindAllStringSubmatch(m[3], -1) {
		v := strings.TrimSpace(f[2])
		switch f[1] {
		case "pin":
			b.Pin = v == "true"
		case "goal":
			b.Goals = []string{}
			for _, g := range strings.Split(v, ",") {
				if g = strings.TrimSpace(g); g != "" {
					b.Goals = append(b.Goals, g)
				}
			}
		case "problem":
			b.Problems = problemNumbers(v)
		default:
			b.Project = v
		}
	}
	b.rest = strings.TrimSpace(bmFieldRe.ReplaceAllString(m[3], ""))
	b.Site = Site(b.URL)
	return b, true
}

// FormatBookmarkLine writes a bookmark's line: brackets escaped, fields in a fixed order, then what else it held.
func FormatBookmarkLine(b Bookmark) string {
	title := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(oneLine(b.Title))
	url := strings.NewReplacer(`\`, `\\`, `(`, `\(`, `)`, `\)`, " ", "%20").Replace(strings.TrimSpace(b.URL))
	line := "- [" + title + "](" + url + ")"
	if b.Pin {
		line += " [pin:: true]"
	}
	if len(b.Goals) > 0 {
		line += " [goal:: " + strings.Join(b.Goals, ", ") + "]"
	}
	if b.Project != "" {
		line += " [project:: " + b.Project + "]"
	}
	if len(b.Problems) > 0 {
		ps := make([]string, len(b.Problems))
		for i, p := range b.Problems {
			ps[i] = strconv.Itoa(p)
		}
		line += " [problem:: " + strings.Join(ps, ", ") + "]"
	}
	if b.rest != "" {
		line += " " + b.rest
	}
	return line
}

func samePath(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ParseBookmarks reads every bookmark with its folder, and every folder once, in file order.
func ParseBookmarks(src string) ([]Bookmark, []BookmarkFolder) {
	items, folders := []Bookmark{}, []BookmarkFolder{}
	seen := map[string]bool{}
	stack := []string{}
	for i, raw := range strings.Split(src, "\n") {
		l := strings.TrimSuffix(raw, "\r")
		if h := bmHeadingRe.FindStringSubmatch(l); h != nil {
			level := len(h[1])
			keep := min(level-2, len(stack))
			stack = append(append([]string{}, stack[:keep]...), h[2])
			if key := strings.Join(stack, "\x00"); !seen[key] {
				seen[key] = true
				folders = append(folders, BookmarkFolder{Path: stack, line: i, level: level})
			}
			continue
		}
		if b, ok := readBookmarkLine(l); ok {
			b.N, b.Folder, b.line = len(items), stack, i
			items = append(items, b)
		}
	}
	return items, folders
}

func topFolder(folders []BookmarkFolder, re *regexp.Regexp, fallback string) string {
	for _, f := range folders {
		if len(f.Path) == 1 && re.MatchString(f.Path[0]) {
			return f.Path[0]
		}
	}
	return fallback
}

// Bookmarks reads Bookmarks.md (empty when missing).
func (b *Brain) Bookmarks() (Bookmarks, error) {
	src, err := os.ReadFile(filepath.Join(b.Root, BookmarksFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Bookmarks{}, err
	}
	items, folders := ParseBookmarks(string(src))
	return Bookmarks{Items: items, Folders: folders}, nil
}

// insertBookmark puts line at the end of folder's own links (else right under its heading), creating the headings it
// lacks at the end of the deepest folder that exists.
func insertBookmark(lines []string, folder []string, line string) ([]string, error) {
	items, folders := ParseBookmarks(strings.Join(lines, "\n"))
	isHeading := func(i int) bool { return bmAnyHeadRe.MatchString(lines[i]) }
	levelAt := func(i int) int {
		if m := bmAnyHeadRe.FindStringSubmatch(lines[i]); m != nil {
			return len(m[1])
		}
		return 0
	}
	depth := len(folder)
	find := func(p []string) *BookmarkFolder {
		for i := range folders {
			if samePath(folders[i].Path, p) {
				return &folders[i]
			}
		}
		return nil
	}
	for depth > 0 && find(folder[:depth]) == nil {
		depth--
	}
	start, level := -1, 1
	if p := find(folder[:depth]); p != nil {
		start, level = p.line, p.level
	}
	var block []string
	var pos int
	if depth == len(folder) {
		last := -1
		for _, it := range items {
			if samePath(it.Folder, folder) {
				last = it.line
			}
		}
		if last >= 0 {
			return insertAt(lines, last+1, line), nil
		}
		pos = start + 1
		for pos < len(lines) && !isHeading(pos) {
			pos++
		}
		if start < 0 {
			pos = len(lines)
			for i := range lines {
				if isHeading(i) && levelAt(i) >= 2 {
					pos = i
					break
				}
			}
		}
	} else {
		if level+len(folder)-depth > 6 {
			return nil, ErrBadInput
		}
		pos = len(lines)
		if start >= 0 {
			pos = start + 1
			for pos < len(lines) && !(isHeading(pos) && levelAt(pos) <= level && levelAt(pos) >= 2) {
				pos++
			}
		}
		for i, name := range folder[depth:] {
			block = append(block, strings.Repeat("#", level+1+i)+" "+name, "")
		}
	}
	block = append(block, line)
	for pos > start+1 && lines[pos-1] == "" {
		pos--
	}
	if pos > 0 && lines[pos-1] != "" {
		block = append([]string{""}, block...)
	}
	if pos < len(lines) && lines[pos] != "" {
		block = append(block, "")
	}
	return append(lines[:pos], append(block, lines[pos:]...)...), nil
}

func insertAt(lines []string, pos int, line string) []string {
	return append(lines[:pos], append([]string{line}, lines[pos:]...)...)
}

func checkFolder(folder []string) ([]string, error) {
	out := make([]string, len(folder))
	for i, f := range folder {
		out[i] = strings.TrimSpace(f)
		if out[i] == "" || strings.ContainsAny(out[i], "\r\n") {
			return nil, ErrBadInput
		}
	}
	if len(out) > bookmarkMaxDepth {
		return nil, ErrBadInput
	}
	return out, nil
}

// BookmarkOp is one change to Bookmarks.md: add a link, move one to a folder, pin/unpin, archive or delete one.
type BookmarkOp struct {
	Action string // add, move, pin, archive, delete
	URL    string
	Title  string
	Folder []string // add: where (none = the inbox); move: to
	N      int
	Item   string // the bookmark's url as the page saw it (refused when it changed)
}

// ChangeBookmark applies one bookmark operation and commits it: `done: bookmarks: cockpit bookmark "…"`.
func (b *Brain) ChangeBookmark(ctx context.Context, op BookmarkOp) (Commit, error) {
	return b.Apply(ctx, func(tx *Tx) (Change, error) {
		src, err := tx.Read(BookmarksFile)
		if err != nil {
			return Change{}, err
		}
		exists := tx.Exists(BookmarksFile)
		if !exists {
			src = bookmarksHeader
		}
		lines := strings.Split(src, "\n")
		items, folders := ParseBookmarks(src)
		var label string
		if op.Action == "add" {
			url := LinkHref(op.URL)
			if url == "" {
				return Change{}, ErrBadInput
			}
			title := oneLine(op.Title)
			if title == "" {
				title = Site(url)
			}
			if len([]rune(title)) > 300 {
				return Change{}, ErrBadInput
			}
			folder := []string{topFolder(folders, bmInboxRe, defaultInbox)}
			if len(op.Folder) > 0 {
				if folder, err = checkFolder(op.Folder); err != nil {
					return Change{}, err
				}
			}
			if lines, err = insertBookmark(lines, folder, FormatBookmarkLine(Bookmark{Title: title, URL: url})); err != nil {
				return Change{}, err
			}
			label = "add " + title
		} else {
			if !exists || op.N < 0 || op.N >= len(items) || items[op.N].URL != op.Item {
				return Change{}, ErrStale
			}
			cur := items[op.N]
			to := cur.Folder
			next := cur
			switch op.Action {
			case "delete":
				lines = append(lines[:cur.line], lines[cur.line+1:]...)
				label = "delete " + cur.Title
			case "pin":
				next.Pin = !cur.Pin
				lines[cur.line] = FormatBookmarkLine(next)
				label = map[bool]string{true: "pin ", false: "unpin "}[next.Pin] + cur.Title
			case "archive", "move":
				if op.Action == "archive" {
					root := topFolder(folders, bmArchiveRe, defaultArchive)
					if len(cur.Folder) > 0 && cur.Folder[0] == root {
						return Change{}, ErrBadInput
					}
					to = []string{root}
					if len(cur.Folder) > 1 {
						to = append(to, cur.Folder[len(cur.Folder)-1])
					}
					label = "archive " + cur.Title
				} else {
					if to, err = checkFolder(op.Folder); err != nil || len(to) == 0 {
						return Change{}, ErrBadInput
					}
					label = "move " + cur.Title + " → " + strings.Join(to, " / ")
				}
				if samePath(to, cur.Folder) {
					return Change{}, nil
				}
				lines = append(lines[:cur.line], lines[cur.line+1:]...)
				if lines, err = insertBookmark(lines, to, FormatBookmarkLine(next)); err != nil {
					return Change{}, err
				}
			default:
				return Change{}, ErrBadInput
			}
		}
		return Change{Files: []string{BookmarksFile}, Project: "bookmarks", Action: "bookmark", Summary: label},
			tx.Write(BookmarksFile, strings.Join(lines, "\n"))
	})
}
