// Package config contains local, non-secret application settings.
package config

import (
	"fmt"
	"time"
)

// ThemeName is a persisted VICTORIA palette name.
type ThemeName string

const (
	ThemeBlue  ThemeName = "blue"
	ThemeRed   ThemeName = "red"
	ThemeWhite ThemeName = "white"
	ThemeBlack ThemeName = "black"
	ThemeGreen ThemeName = "green"
)

// Settings contains only local preferences. Network credentials, tokens, and
// telemetry configuration are intentionally not part of this structure.
type Settings struct {
	Theme          ThemeName
	SampleInterval time.Duration
}

// DefaultSettings returns safe local defaults.
func DefaultSettings() Settings {
	return Settings{Theme: ThemeBlue, SampleInterval: 2 * time.Second}
}

// Validate rejects invalid persisted values before they reach the UI.
func (s Settings) Validate() error {
	switch s.Theme {
	case ThemeBlue, ThemeRed, ThemeWhite, ThemeBlack, ThemeGreen:
	default:
		return fmt.Errorf("unknown theme %q", s.Theme)
	}
	if s.SampleInterval <= 0 {
		return fmt.Errorf("sample interval must be positive")
	}
	return nil
}

// Normalize applies defaults to a partially loaded configuration.
func Normalize(s Settings) (Settings, error) {
	defaults := DefaultSettings()
	if s.Theme == "" {
		s.Theme = defaults.Theme
	}
	if s.SampleInterval == 0 {
		s.SampleInterval = defaults.SampleInterval
	}
	if err := s.Validate(); err != nil {
		return Settings{}, err
	}
	return s, nil
}
