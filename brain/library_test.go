package brain_test

import (
	"strings"
	"testing"

	"app/brain"
	"app/brain/braintest"
)

func library(t *testing.T, showPrivate bool) *brain.Library {
	t.Helper()
	lib, err := brain.New(braintest.Fixture(), showPrivate).Library()
	if err != nil {
		t.Fatal(err)
	}
	return lib
}

func TestTheTreeListsVisibleFoldersAndNotesWithoutPrivateFiles(t *testing.T) {
	tree := library(t, false).Tree()
	var names []string
	for _, f := range tree.Folders {
		names = append(names, f.Label)
	}
	if got := strings.Join(names, ","); got != "Projets,Domaines,Ressources,Archives" {
		t.Fatalf("top folders %q", got)
	}
	all := ""
	var walk func(f brain.TreeFolder)
	walk = func(f brain.TreeFolder) {
		all += f.Path + ";"
		for _, n := range f.Notes {
			all += n.Path + ";"
		}
		for _, c := range f.Folders {
			walk(c)
		}
	}
	walk(tree)
	for _, hidden := range []string{"areas/family", "areas/finance", "resources/identity", "files/"} {
		if strings.Contains(all, hidden) {
			t.Errorf("tree shows %s", hidden)
		}
	}
	if !strings.Contains(all, "resources/reference/Books/Book - Atomic Habits.md") {
		t.Fatal("book missing")
	}
}

func TestTheSearchFindsByTitleOrTextAndFiltersByScope(t *testing.T) {
	lib := library(t, false)
	if hits := lib.Search("atomic", "all", 10); len(hits) != 2 || hits[0].Scope != "books" || hits[1].Snippet != "Atomic Habits — James Clear | 2026-11 | read" {
		t.Fatalf("title: %+v", hits)
	}
	if hits := lib.Search("ete habits", "sources", 10); len(hits) != 1 || hits[0].Title != "A talk about été habits" {
		t.Fatalf("text without accents: %+v", hits)
	}
	if hits := lib.Search("habits", "projects", 10); len(hits) != 0 {
		t.Fatalf("scope: %+v", hits)
	}
	if hits := lib.Search("passport", "all", 10); len(hits) != 0 {
		t.Fatalf("private found: %+v", hits)
	}
	if c := lib.Counts(); c["books"] != 1 || c["sources"] != 2 {
		t.Fatalf("counts %v", c)
	}
}

func TestTheHomeShowsWhereToStartAndTheBrainHealth(t *testing.T) {
	lib := library(t, false)
	s := lib.Start()
	if len(s.Read) != 1 || s.Read[0].Title != "Atomic Habits" || len(s.Sources) != 1 || s.Sources[0].Path != "resources/sources/2026-12-01 A talk.md" {
		t.Fatalf("start %+v", s)
	}
	h := lib.Health()
	if len(h.Broken) != 1 || h.Broken[0].To != "resources/reference/Missing.md" {
		t.Fatalf("broken %+v", h.Broken)
	}
	if len(h.Undistilled) != 1 || h.Undistilled[0].Title != "Guide" {
		t.Fatalf("undistilled %+v", h.Undistilled)
	}
}

func TestTheMapDrawsNotesAndLinksAndCanHideThePrivate(t *testing.T) {
	m := library(t, true).Map(false)
	private := 0
	for _, n := range m.Nodes {
		if n.Private {
			private++
		}
	}
	if private == 0 || len(m.Edges) < 3 {
		t.Fatalf("nodes %d private %d edges %d", len(m.Nodes), private, len(m.Edges))
	}
	again := library(t, true).Map(false)
	if again.Nodes[0].X != m.Nodes[0].X {
		t.Fatal("layout not deterministic")
	}
	for _, n := range library(t, true).Map(true).Nodes {
		if n.Private {
			t.Fatalf("private on the map: %s", n.Path)
		}
	}
}
