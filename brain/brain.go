// Package brain reads and writes the owner's second brain: areas and projects, their todos, and notes. No HTTP, no
// framework. Writes go through Apply: one git commit each, never pushed (policy until the go/no-go).
package brain

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalid  = errors.New("brain: invalid note path")
	ErrNotFound = errors.New("brain: note not found")
)

// PrivateDirs are the private parts of the brain: family, kids, finances, legal matters, identity.
var PrivateDirs = []string{
	"areas/family",
	"areas/kids",
	"areas/finance",
	"projects/legal",
	"resources/identity",
}

// workRoots are the folders walked for areas and projects; archives stay out.
var workRoots = []string{"projects", "areas"}

func IsPrivate(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, d := range PrivateDirs {
		if rel == d || strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}

type Brain struct {
	Root        string
	ShowPrivate bool
	mu          sync.Mutex // one write at a time

	libMu    sync.Mutex
	lib      *Library
	libStamp string
	libAt    time.Time
}

func New(root string, showPrivate bool) *Brain {
	return &Brain{Root: root, ShowPrivate: showPrivate}
}

type Folder struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Status  string `json:"status"`
	Open    int    `json:"open"`
}

// Folders lists every area and project (a folder with an About.md under a work root), sorted by title.
func (b *Brain) Folders() ([]Folder, error) {
	todos, err := b.Todos()
	if err != nil {
		return nil, err
	}
	open := map[string]int{}
	for _, t := range todos {
		open[t.Folder]++
	}

	var folders []Folder
	err = b.walkFolders(func(rel string) error {
		f, err := b.folder(rel)
		if err != nil {
			return err
		}
		f.Open = open[rel]
		folders = append(folders, f)
		return nil
	})

	sort.SliceStable(folders, func(i, j int) bool {
		return strings.ToLower(folders[i].Title) < strings.ToLower(folders[j].Title)
	})
	return folders, err
}

func (b *Brain) walkFolders(visit func(rel string) error) error {
	for _, root := range workRoots {
		err := filepath.WalkDir(filepath.Join(b.Root, root), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				return err
			}
			if !d.IsDir() {
				return nil
			}
			rel := b.rel(p)
			if b.hidden(rel) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, "About.md")); err == nil {
				return visit(rel)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (b *Brain) folder(rel string) (Folder, error) {
	text, err := os.ReadFile(filepath.Join(b.Root, rel, "About.md"))
	if err != nil {
		return Folder{}, err
	}
	meta, body := frontmatter(string(text))

	kind := meta["type"]
	if kind != "area" && kind != "project" {
		kind = strings.TrimSuffix(strings.SplitN(rel, "/", 2)[0], "s")
	}

	return Folder{
		Path:    rel,
		Kind:    kind,
		Title:   firstOf(meta["title_fr"], heading(body), filepath.Base(rel)),
		Summary: firstOf(meta["summary_fr"], meta["summary"], firstSentence(body)),
		Status:  meta["status"],
	}, nil
}

func (b *Brain) rel(abs string) string {
	r, err := filepath.Rel(b.Root, abs)
	if err != nil {
		return abs
	}
	return filepath.ToSlash(r)
}

// hidden says whether a folder stays out of every list: dot folders, private `files/`, and private parts unless shown.
func (b *Brain) hidden(rel string) bool {
	base := filepath.Base(rel)
	if strings.HasPrefix(base, ".") || base == "files" {
		return true
	}
	return !b.ShowPrivate && IsPrivate(rel)
}

func frontmatter(text string) (map[string]string, string) {
	meta := map[string]string{}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return meta, text
	}
	end := strings.Index(text[4:], "\n---")
	if end < 0 {
		return meta, text
	}
	block, rest := text[4:4+end], text[4+end+4:]
	rest = strings.TrimPrefix(rest, "\n")

	sc := bufio.NewScanner(strings.NewReader(block))
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '-' {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		meta[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
	}
	return meta, rest
}

var headingRe = regexp.MustCompile(`(?m)^#\s+(.+?)\s*$`)

func heading(body string) string {
	if m := headingRe.FindStringSubmatch(body); m != nil {
		return m[1]
	}
	return ""
}

var sentenceEnd = regexp.MustCompile(`[.!?](\s|$)`)

// firstSentence is the first sentence of the first paragraph under the title, the cockpit's fallback summary.
func firstSentence(body string) string {
	for _, para := range strings.Split(body, "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" || strings.HasPrefix(para, "#") || strings.HasPrefix(para, "-") || strings.HasPrefix(para, "|") {
			continue
		}
		para = strings.Join(strings.Fields(para), " ")
		if loc := sentenceEnd.FindStringIndex(para); loc != nil {
			return para[:loc[0]+1]
		}
		return para
	}
	return ""
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
