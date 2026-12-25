// Package victoria exposes the single product version embedded at build time.
package victoria

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var embeddedVersion string

// Version returns the canonical VERSION value without whitespace.
func Version() string {
	return strings.TrimSpace(embeddedVersion)
}
