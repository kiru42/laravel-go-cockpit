package feature_test

import (
	"net/url"
	"testing"
)

func TestTheLanguageIsFrenchByDefaultAndKeptInACookie(t *testing.T) {
	client := onMonday(t)
	client.Get("/today").AssertProp("lang", "fr")

	client.Post("/settings/language", url.Values{"lang": {"en"}}).AssertCookie("lang", "en")
	client.WithCookie("lang", "en").Get("/today").AssertProp("lang", "en")
	client.Post("/settings/language", url.Values{"lang": {"de"}}).AssertCookieMissing("lang")
}
