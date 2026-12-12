package brain

import (
	"errors"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Layout of the brain the Brain view reads (`@cockpit/core/layout`).
const (
	ReadingList  = "resources/reference/Reading List.md"
	BooksDir     = "resources/reference/Books"
	SourcesDir   = "resources/sources"
	SourcesIndex = "resources/sources/INDEX.md"
)

// LibNote is one visible note of the brain, read for the tree, the search, the home and the map.
type LibNote struct {
	Path    string   `json:"path"`
	Title   string   `json:"title"`
	Scope   string   `json:"scope"`
	Distill string   `json:"-"`
	Links   []string `json:"-"`
	Broken  []string `json:"-"`
	text    string
	folded  string // title + text, lowered and without accents, for the search
}

// Library is every visible Markdown note (no `.git`, no `files/`, no dot folder, private parts hidden unless shown).
type Library struct {
	Notes  []LibNote
	byPath map[string]int
}

var (
	mdLinkRe   = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	wikiLinkRe = regexp.MustCompile(`\[\[([^\]|#]+)(?:[#|][^\]]*)?\]\]`)
)

// Library reads every visible note; it is kept while the brain's history does not move, for 2 minutes at most.
func (b *Brain) Library() (*Library, error) {
	stamp := b.historyStamp()
	b.libMu.Lock()
	defer b.libMu.Unlock()
	if b.lib != nil && b.libStamp == stamp && time.Since(b.libAt) < 2*time.Minute {
		return b.lib, nil
	}
	lib, err := b.readLibrary()
	if err == nil {
		b.lib, b.libStamp, b.libAt = lib, stamp, time.Now()
	}
	return lib, err
}

// historyStamp moves with every commit, pull or revert: the reflog of HEAD.
func (b *Brain) historyStamp() string {
	st, err := os.Stat(filepath.Join(b.Root, ".git", "logs", "HEAD"))
	if err != nil {
		return ""
	}
	return st.ModTime().String() + "/" + strconv.FormatInt(st.Size(), 10)
}

func (b *Brain) readLibrary() (*Library, error) {
	lib := &Library{byPath: map[string]int{}}
	err := filepath.WalkDir(b.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		rel := b.rel(p)
		if d.IsDir() {
			if rel != "." && b.hidden(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".md") || d.Type()&fs.ModeSymlink != 0 || (!b.ShowPrivate && IsPrivate(rel)) {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		meta, body := frontmatter(string(src))
		lib.byPath[rel] = len(lib.Notes)
		lib.Notes = append(lib.Notes, LibNote{
			Path:    rel,
			Title:   firstOf(meta["title_fr"], heading(body), strings.TrimSuffix(path.Base(rel), ".md")),
			Distill: meta["distill"],
			Links:   rawLinks(rel, body),
			text:    body,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	books := lib.books()
	byName := map[string]string{}
	for _, n := range lib.Notes {
		byName[strings.ToLower(strings.TrimSuffix(path.Base(n.Path), ".md"))] = n.Path
	}
	for i := range lib.Notes {
		n := &lib.Notes[i]
		n.Scope = scopeOf(n.Path, books)
		n.folded = fold(n.Title) + "\n" + fold(n.text)
		var links []string
		for _, l := range n.Links {
			if strings.HasPrefix(l, "wiki:") {
				if to, ok := byName[strings.ToLower(strings.TrimPrefix(l, "wiki:"))]; ok {
					links = append(links, to)
				}
				continue
			}
			if _, ok := lib.byPath[l]; ok {
				links = append(links, l)
			} else if !strings.Contains("/"+l, "/files/") && !(IsPrivate(l) && !b.ShowPrivate) {
				if _, err := os.Stat(filepath.Join(b.Root, filepath.FromSlash(l))); err != nil {
					n.Broken = append(n.Broken, l)
				}
			}
		}
		n.Links = links
	}
	return lib, nil
}

// rawLinks are a note's links to other notes: relative Markdown links resolved from its folder, and `wiki:Name`.
func rawLinks(from, body string) []string {
	var out []string
	for _, m := range mdLinkRe.FindAllStringSubmatch(body, -1) {
		target := m[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		target, _, _ = strings.Cut(target, "#")
		if t, err := url.PathUnescape(target); err == nil {
			target = t
		}
		if !strings.HasSuffix(target, ".md") {
			continue
		}
		p := path.Clean(path.Join(path.Dir(from), target))
		if strings.HasPrefix(target, "/") {
			p = path.Clean(strings.TrimPrefix(target, "/"))
		}
		if !strings.HasPrefix(p, "../") {
			out = append(out, p)
		}
	}
	for _, m := range wikiLinkRe.FindAllStringSubmatch(body, -1) {
		out = append(out, "wiki:"+strings.TrimSuffix(strings.TrimSpace(m[1]), ".md"))
	}
	return out
}

// books: the Books folder and every page the Reading List links to.
func (l *Library) books() map[string]bool {
	out := map[string]bool{}
	if i, ok := l.byPath[ReadingList]; ok {
		for _, to := range rawLinks(ReadingList, l.Notes[i].text) {
			out[to] = true
		}
	}
	return out
}

func scopeOf(p string, books map[string]bool) string {
	switch {
	case books[p] || strings.HasPrefix(p, BooksDir+"/"):
		return "books"
	case strings.HasPrefix(p, SourcesDir+"/"):
		return "sources"
	case strings.HasPrefix(p, "projects/"):
		return "projects"
	case strings.HasPrefix(p, "areas/"):
		return "areas"
	}
	return ""
}

// ---------- tree ----------

// TreeFolder is a folder of the tree: its notes and sub-folders.
type TreeFolder struct {
	Name    string       `json:"name"`
	Path    string       `json:"path"`
	Label   string       `json:"label"`
	Hint    string       `json:"hint"`
	Notes   []NoteRef    `json:"notes"`
	Folders []TreeFolder `json:"folders"`
	Count   int          `json:"count"`
}

type NoteRef struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

// TopNames are the top folders as people read them.
var TopNames = map[string][2]string{
	"projects":  {"Projets", "ce qui a une fin et une date"},
	"areas":     {"Domaines", "ce que tu entretiens toujours"},
	"resources": {"Ressources", "livres, sources, idées, journal, listes"},
	"archives":  {"Archives", "projets finis ou abandonnés"},
}

// Tree is the brain's folders and notes, top folders in PARA order, then the notes at the root.
func (l *Library) Tree() TreeFolder {
	root := TreeFolder{Name: "", Label: "Brain"}
	for _, n := range l.Notes {
		parts := strings.Split(n.Path, "/")
		f := &root
		for i, dir := range parts[:len(parts)-1] {
			j := -1
			for k := range f.Folders {
				if f.Folders[k].Name == dir {
					j = k
				}
			}
			if j < 0 {
				p := strings.Join(parts[:i+1], "/")
				label, hint := dir, ""
				if i == 0 {
					if t, ok := TopNames[dir]; ok {
						label, hint = t[0], t[1]
					}
				}
				f.Folders = append(f.Folders, TreeFolder{Name: dir, Path: p, Label: label, Hint: hint})
				j = len(f.Folders) - 1
			}
			f = &f.Folders[j]
		}
		f.Notes = append(f.Notes, NoteRef{Path: n.Path, Title: n.Title})
	}
	order := map[string]int{"projects": 0, "areas": 1, "resources": 2, "archives": 3}
	var sortTree func(f *TreeFolder, top bool) int
	sortTree = func(f *TreeFolder, top bool) int {
		sort.SliceStable(f.Notes, func(i, j int) bool { return strings.ToLower(f.Notes[i].Title) < strings.ToLower(f.Notes[j].Title) })
		sort.SliceStable(f.Folders, func(i, j int) bool {
			if top {
				oi, iok := order[f.Folders[i].Name]
				oj, jok := order[f.Folders[j].Name]
				if iok != jok {
					return iok
				}
				if iok {
					return oi < oj
				}
			}
			return strings.ToLower(f.Folders[i].Label) < strings.ToLower(f.Folders[j].Label)
		})
		f.Count = len(f.Notes)
		for i := range f.Folders {
			f.Count += sortTree(&f.Folders[i], false)
		}
		if f.Notes == nil {
			f.Notes = []NoteRef{}
		}
		if f.Folders == nil {
			f.Folders = []TreeFolder{}
		}
		return f.Count
	}
	sortTree(&root, true)
	return root
}

// ---------- search ----------

// Hit is a note found by the search, with the passage that matched.
type Hit struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	Scope   string `json:"scope"`
	Snippet string `json:"snippet"`
}

// Scopes are the search filters: Tout, Livres, Sources, Projets, Domaines.
var Scopes = []string{"all", "books", "sources", "projects", "areas"}

// fold lowers a text and drops its accents, for a search that finds « éte » with « ete ».
func fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, strings.ToLower(s))
	if err != nil {
		return strings.ToLower(s)
	}
	return out
}

// Search finds the notes whose title or text holds every word of q, titles first; scope narrows to one filter.
func (l *Library) Search(q, scope string, limit int) []Hit {
	words := strings.Fields(fold(q))
	if len(words) == 0 {
		return []Hit{}
	}
	type scored struct {
		hit   Hit
		score int
	}
	var all []scored
	for _, n := range l.Notes {
		if scope != "" && scope != "all" && n.Scope != scope {
			continue
		}
		title, text, _ := strings.Cut(n.folded, "\n")
		score := 0
		ok := true
		for _, w := range words {
			switch {
			case strings.Contains(title, w):
				score += 10
			case strings.Contains(text, w):
				score++
			default:
				ok = false
			}
		}
		if !ok {
			continue
		}
		all = append(all, scored{Hit{Path: n.Path, Title: n.Title, Scope: n.Scope, Snippet: snippet(n.text, words[0])}, score})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].hit.Title < all[j].hit.Title
	})
	out := []Hit{}
	for i := 0; i < len(all) && i < limit; i++ {
		out = append(out, all[i].hit)
	}
	return out
}

func snippet(text, word string) string {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if strings.Contains(fold(line), word) {
			line = mdLinkRe.ReplaceAllStringFunc(line, func(l string) string { return l[1:strings.Index(l, "](")] })
			line = strings.TrimSpace(strings.Trim(strings.TrimLeft(line, "#->* "), "| "))
			if r := []rune(line); len(r) > 180 {
				line = string(r[:177]) + "…"
			}
			return line
		}
	}
	return ""
}

// Counts are how many notes each search filter holds.
func (l *Library) Counts() map[string]int {
	out := map[string]int{"all": len(l.Notes)}
	for _, n := range l.Notes {
		if n.Scope != "" {
			out[n.Scope]++
		}
	}
	return out
}

// ---------- home ----------

// Start is « Par où commencer »: books read and the last sources filed.
type Start struct {
	Read    []NoteRef `json:"read"`
	Sources []NoteRef `json:"sources"`
}

var tableLinkRe = regexp.MustCompile(`^\|\s*\[([^\]]+)\]\(([^)]+)\)`)

// Start reads the Reading List's « ## Read » rows and the last rows of the sources index.
func (l *Library) Start() Start {
	s := Start{Read: []NoteRef{}, Sources: []NoteRef{}}
	if i, ok := l.byPath[ReadingList]; ok {
		section := ""
		for _, line := range strings.Split(l.Notes[i].text, "\n") {
			if strings.HasPrefix(line, "## ") {
				section = strings.TrimSpace(line[3:])
				continue
			}
			if section == "Read" {
				if ref, ok := l.rowLink(ReadingList, line); ok {
					s.Read = append(s.Read, ref)
				}
			}
		}
	}
	if i, ok := l.byPath[SourcesIndex]; ok {
		var rows []NoteRef
		for _, line := range strings.Split(l.Notes[i].text, "\n") {
			cells := strings.Split(line, "|")
			if len(cells) < 3 {
				continue
			}
			if ref, ok := l.rowLink(SourcesIndex, "|"+cells[2]); ok {
				rows = append(rows, ref)
			}
		}
		for j := len(rows) - 1; j >= 0 && len(s.Sources) < 5; j-- {
			s.Sources = append(s.Sources, rows[j])
		}
	}
	return s
}

func (l *Library) rowLink(from, line string) (NoteRef, bool) {
	m := tableLinkRe.FindStringSubmatch(line)
	if m == nil {
		return NoteRef{}, false
	}
	links := rawLinks(from, "["+m[1]+"]("+m[2]+")")
	if len(links) == 0 {
		return NoteRef{}, false
	}
	if _, ok := l.byPath[links[0]]; !ok {
		return NoteRef{}, false
	}
	return NoteRef{Path: links[0], Title: m[1]}, true
}

// Health is « Santé du brain »: links to notes that do not exist, and reference pages never distilled.
type Health struct {
	Broken      []BrokenLink `json:"broken"`
	Undistilled []NoteRef    `json:"undistilled"`
}

type BrokenLink struct {
	From  string `json:"from"`
	Title string `json:"title"`
	To    string `json:"to"`
}

// Health lists the broken links (private `files/` left out) and the `resources/reference` pages at distill 0 or none.
func (l *Library) Health() Health {
	h := Health{Broken: []BrokenLink{}, Undistilled: []NoteRef{}}
	for _, n := range l.Notes {
		for _, to := range n.Broken {
			h.Broken = append(h.Broken, BrokenLink{From: n.Path, Title: n.Title, To: to})
		}
		if strings.HasPrefix(n.Path, "resources/reference/") && (n.Distill == "" || n.Distill == "0") {
			h.Undistilled = append(h.Undistilled, NoteRef{Path: n.Path, Title: n.Title})
		}
	}
	return h
}

// ---------- map ----------

// MapNode is a note on the brain map.
type MapNode struct {
	Path    string  `json:"path"`
	Title   string  `json:"title"`
	Kind    string  `json:"kind"`
	Private bool    `json:"private"`
	Links   int     `json:"links"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	R       float64 `json:"r"`
}

// BrainMap is the notes and their links, laid out once (deterministic: same brain, same map).
type BrainMap struct {
	Width  float64   `json:"width"`
	Height float64   `json:"height"`
	Nodes  []MapNode `json:"nodes"`
	Edges  [][2]int  `json:"edges"`
}

// Map lays the notes out with a force layout (Fruchterman–Reingold, fixed start on a spiral, no randomness). With
// hidePrivate the private notes stay off the map even when shown elsewhere.
func (l *Library) Map(hidePrivate bool) BrainMap {
	const W, H = 1600.0, 1100.0
	var notes []LibNote
	for _, n := range l.Notes {
		if !(hidePrivate && IsPrivate(n.Path)) {
			notes = append(notes, n)
		}
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Path < notes[j].Path })
	index := map[string]int{}
	for i, n := range notes {
		index[n.Path] = i
	}
	seen := map[[2]int]bool{}
	edges := [][2]int{}
	deg := make([]int, len(notes))
	for i, n := range notes {
		for _, to := range n.Links {
			j, ok := index[to]
			if !ok || j == i {
				continue
			}
			k := [2]int{min(i, j), max(i, j)}
			if !seen[k] {
				seen[k] = true
				edges = append(edges, [2]int{i, j})
				deg[i]++
				deg[j]++
			}
		}
	}
	n := len(notes)
	x, y := make([]float64, n), make([]float64, n)
	for i := range notes {
		a := float64(i) * 2.399963 // golden angle
		r := 18 * math.Sqrt(float64(i)+1)
		x[i], y[i] = W/2+r*math.Cos(a), H/2+r*math.Sin(a)
	}
	if n > 1 {
		k := math.Sqrt(W * H / float64(n))
		temp := W / 8
		dx, dy := make([]float64, n), make([]float64, n)
		for it := 0; it < 200; it++ {
			for i := range dx {
				dx[i], dy[i] = 0, 0
			}
			for i := 0; i < n; i++ {
				if deg[i] == 0 {
					continue
				}
				for j := i + 1; j < n; j++ {
					if deg[j] == 0 {
						continue
					}
					ddx, ddy := x[i]-x[j], y[i]-y[j]
					d2 := ddx*ddx + ddy*ddy + 0.01
					f := k * k / d2
					dx[i] += ddx * f
					dy[i] += ddy * f
					dx[j] -= ddx * f
					dy[j] -= ddy * f
				}
			}
			for _, e := range edges {
				a, b := e[0], e[1]
				ddx, ddy := x[a]-x[b], y[a]-y[b]
				d := math.Sqrt(ddx*ddx+ddy*ddy) + 0.01
				// hub links pull less (an index note would otherwise collapse everything onto itself)
				f := d / k / math.Sqrt(float64(deg[a]*deg[b]))
				dx[a] -= ddx * f
				dy[a] -= ddy * f
				dx[b] += ddx * f
				dy[b] += ddy * f
			}
			for i := 0; i < n; i++ {
				if deg[i] == 0 {
					continue
				}
				// gravity keeps unlinked notes near the middle instead of on the edges
				dx[i] += (W/2 - x[i]) * 0.012
				dy[i] += (H/2 - y[i]) * 0.012
				d := math.Sqrt(dx[i]*dx[i]+dy[i]*dy[i]) + 0.01
				step := math.Min(d, temp)
				x[i] += dx[i] / d * step
				y[i] += dy[i] / d * step
			}
			temp = math.Max(1, temp*0.97)
		}
		// notes with no link go in rows at the bottom; the linked ones fill the frame above them
		isolated := 0
		minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for i := range x {
			if deg[i] == 0 {
				isolated++
				continue
			}
			minX, maxX = math.Min(minX, x[i]), math.Max(maxX, x[i])
			minY, maxY = math.Min(minY, y[i]), math.Max(maxY, y[i])
		}
		perRow := 96
		band := float64((isolated+perRow-1)/perRow) * 16
		sc := math.Min((W-60)/math.Max(1, maxX-minX), (H-60-band)/math.Max(1, maxY-minY))
		ox, oy := (W-(maxX-minX)*sc)/2, (H-band-(maxY-minY)*sc)/2
		k2 := 0
		for i := range x {
			if deg[i] == 0 {
				x[i], y[i] = 30+float64(k2%perRow)*16, H-band+float64(k2/perRow)*16
				k2++
				continue
			}
			x[i], y[i] = ox+(x[i]-minX)*sc, oy+(y[i]-minY)*sc
		}
	}
	nodes := make([]MapNode, n)
	for i, note := range notes {
		kind := strings.SplitN(note.Path, "/", 2)[0]
		if !strings.Contains(note.Path, "/") {
			kind = "root"
		}
		nodes[i] = MapNode{
			Path: note.Path, Title: note.Title, Kind: kind, Private: IsPrivate(note.Path), Links: deg[i],
			X: math.Round(x[i]*10) / 10, Y: math.Round(y[i]*10) / 10, R: math.Round((2.5+math.Sqrt(float64(deg[i]))*1.6)*10) / 10,
		}
	}
	return BrainMap{Width: W, Height: H, Nodes: nodes, Edges: edges}
}
