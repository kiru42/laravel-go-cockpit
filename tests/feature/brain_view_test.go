package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
)

func TestTheBrainHomeShowsWhereToStartAndItsHealth(t *testing.T) {
	client := onMonday(t)
	client.Get("/brain").
		AssertOK().
		AssertInertia("Brain/Home").
		AssertProp("start.read.0.title", "Atomic Habits").
		AssertProp("start.sources.0.path", "resources/sources/2026-12-01 A talk.md").
		AssertProp("health.broken.0.to", "resources/reference/Missing.md").
		AssertProp("tops.0.label", "Projets").
		AssertDontSee("Passport")
}

func TestTheBrainTreeHidesPrivateParts(t *testing.T) {
	onMonday(t).Get("/brain/tree").
		AssertOK().
		AssertInertia("Brain/Tree").
		AssertProp("tree.folders.1.label", "Domaines").
		AssertDontSee("areas/finance").
		AssertDontSee("Passport")
}

func TestTheBrainSearchFiltersByScope(t *testing.T) {
	client := onMonday(t)
	client.Get("/brain/search?q=habits&scope=books").
		AssertOK().
		AssertInertia("Brain/Search").
		AssertProp("hits.0.title", "Atomic Habits").
		AssertPropMissing("hits.1").
		AssertProp("counts.books", 1)
	client.Get("/brain/search?q=habits&scope=nope").AssertProp("scope", "all")
}

func TestTheBrainMapCanHideThePrivate(t *testing.T) {
	client := onMonday(t, laraveltest.Env(map[string]string{"BRAIN_SHOW_PRIVATE": "true"}))
	client.Get("/brain/map").AssertOK().AssertInertia("Brain/Map").AssertSee("areas/finance/About.md")
	client.Get("/brain/map?private=hide").AssertOK().AssertDontSee("areas/finance/About.md").AssertProp("hidePrivate", true)
}
