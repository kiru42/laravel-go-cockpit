package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func onMonday(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	client := tests.New(t, with...)
	client.TravelTo(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
	return client
}

func TestTheHomePageListsDatedTodosByDay(t *testing.T) {
	client := onMonday(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Todos/Index").
		AssertProp("today", "2026-12-07").
		AssertProp("overdue.0.text", "Month deadline").
		AssertProp("overdue.1.text", "Write the overdue report").
		AssertProp("overdue.1.dueLabel", "1 déc.").
		AssertProp("overdue.1.folderTitle", "Projet Alpha").
		AssertProp("todayTodos.0.text", "Book the doctor").
		AssertProp("todayTodos.0.estLabel", "5 min").
		AssertProp("todayTodos.1.text", "Call the bank today").
		AssertProp("upcoming.0.text", "Ship the beta").
		AssertProp("upcoming.1.dueLabel", "T1 2027").
		AssertProp("undated", 1).
		AssertDontSee("secret")
}

func TestTheHomePageShowsPrivateTodosOnlyWhenAsked(t *testing.T) {
	client := onMonday(t, laraveltest.Env(map[string]string{"BRAIN_SHOW_PRIVATE": "true"}))

	client.Get("/").AssertOK().AssertSee("Family secret todo")
}

func TestTheFoldersPageListsAreasAndProjects(t *testing.T) {
	client := onMonday(t)

	client.Get("/folders").
		AssertOK().
		AssertInertia("Folders/Index").
		AssertProp("areas.0.title", "Santé").
		AssertProp("areas.0.path", "areas/health").
		AssertProp("projects.0.title", "Beta — a paused project").
		AssertProp("projects.1.title", "Projet Alpha").
		AssertProp("projects.1.summary", "Le projet alpha, un projet de test").
		AssertProp("projects.1.open", 5).
		AssertDontSee("Famille")
}

func TestANoteRendersAsHTML(t *testing.T) {
	client := onMonday(t)

	client.Get("/notes?path=resources/reference/Guide.md").
		AssertOK().
		AssertInertia("Notes/Show").
		AssertProp("path", "resources/reference/Guide.md").
		AssertProp("title", "Guide").
		AssertProp("crumbs.0.label", "resources")

	html := client.Get("/notes?path=resources/reference/Guide.md").Prop[string]("html")
	if !strings.Contains(html, "<strong>bold</strong>") || strings.Contains(html, "<script") {
		t.Errorf("html = %s", html)
	}
}

func TestPrivateAndUnsafeNotesAreRefused(t *testing.T) {
	client := onMonday(t)

	client.Get("/notes?path=areas/family/About.md").AssertNotFound()
	client.Get("/notes?path=../../README.md").AssertNotFound()
	client.Get("/notes?path=areas/health/files/Secret%20scan.md").AssertNotFound()
	client.Get("/notes?path=projects/alpha/Nope.md").AssertNotFound()
	client.Get("/notes").AssertStatus(400)
}
