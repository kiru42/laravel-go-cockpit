package feature_test

import "testing"

func TestTheAppCanBeInstalledWithTheCockpitIcon(t *testing.T) {
	client := onMonday(t)
	client.Get("/manifest.webmanifest").AssertOK().AssertSee(`"short_name": "Cockpit Go"`).AssertSee("/icons/icon-512.png")
	client.Get("/icons/icon-192.png").AssertOK()
	client.Get("/sw.js").AssertOK().AssertSee("networkFirst")
	client.Get("/today").AssertSee(`rel="manifest"`).AssertSee(`rel="apple-touch-icon"`)
}
