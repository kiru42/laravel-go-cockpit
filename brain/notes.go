package brain

import (
	"bytes"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Note struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	HTML  string `json:"html"`
}

// Note reads one Markdown note and renders it: frontmatter and title left out (the page shows the title), raw HTML
// dropped, links to other notes pointed at the note viewer. Paths out of the brain, private, in `files/` or not
// Markdown are refused, symlinks included.
func (b *Brain) Note(rel string) (Note, error) {
	clean, err := b.notePath(rel)
	if err != nil {
		return Note{}, err
	}
	abs := filepath.Join(b.Root, filepath.FromSlash(clean))

	real, err := filepath.EvalSymlinks(abs)
	if errors.Is(err, fs.ErrNotExist) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, err
	}
	root, err := filepath.EvalSymlinks(b.Root)
	if err != nil {
		return Note{}, err
	}
	realRel, err := filepath.Rel(root, real)
	if err != nil {
		return Note{}, ErrInvalid
	}
	if _, err := b.notePath(filepath.ToSlash(realRel)); err != nil {
		return Note{}, err
	}

	src, err := os.ReadFile(real)
	if err != nil {
		return Note{}, ErrNotFound
	}
	meta, body := frontmatter(string(src))
	title := firstOf(meta["title_fr"], heading(body), strings.TrimSuffix(path.Base(clean), ".md"))

	html, err := render(dropTitle(body), clean)
	if err != nil {
		return Note{}, err
	}
	return Note{Path: clean, Title: title, HTML: html}, nil
}

func (b *Brain) notePath(rel string) (string, error) {
	if rel == "" || strings.ContainsRune(rel, 0) || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") {
		return "", ErrInvalid
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == ".." {
			return "", ErrInvalid
		}
	}
	clean := path.Clean(rel)
	if !strings.HasSuffix(clean, ".md") {
		return "", ErrInvalid
	}
	for _, seg := range strings.Split(path.Dir(clean), "/") {
		if seg == "files" || strings.HasPrefix(seg, ".") && seg != "." {
			return "", ErrInvalid
		}
	}
	if !b.ShowPrivate && IsPrivate(clean) {
		return "", ErrNotFound
	}
	return clean, nil
}

func dropTitle(body string) string {
	if loc := headingRe.FindStringIndex(body); loc != nil {
		return body[:loc[0]] + body[loc[1]:]
	}
	return body
}

func render(body, notePath string) (string, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(noteLinks{dir: path.Dir(notePath)}, 100))),
	)
	var out bytes.Buffer
	if err := md.Convert([]byte(body), &out); err != nil {
		return "", err
	}
	return out.String(), nil
}

// noteLinks points relative links to `.md` notes at the in-app viewer...
type noteLinks struct{ dir string }

func (n noteLinks) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := node.(*ast.Link)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		dest := string(link.Destination)
		if strings.Contains(dest, "://") || strings.HasPrefix(dest, "#") || strings.HasPrefix(dest, "mailto:") {
			return ast.WalkContinue, nil
		}
		target, _, _ := strings.Cut(dest, "#")
		target, err := url.PathUnescape(target)
		if err != nil || !strings.HasSuffix(target, ".md") {
			return ast.WalkContinue, nil
		}
		resolved := path.Clean(path.Join(n.dir, target))
		link.Destination = []byte("/notes?path=" + url.QueryEscape(resolved))
		return ast.WalkContinue, nil
	})
}
