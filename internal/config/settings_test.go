package config

import (
	"testing"
	"time"
)

func TestNormalizeSettings(t *testing.T) {
	settings, err := Normalize(Settings{})
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != ThemeBlue || settings.SampleInterval != 2*time.Second {
		t.Fatalf("unexpected defaults: %#v", settings)
	}
	if _, err := Normalize(Settings{Theme: "unknown"}); err == nil {
		t.Fatal("unknown theme must be rejected")
	}
}
