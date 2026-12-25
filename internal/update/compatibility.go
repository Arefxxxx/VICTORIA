package update

import (
	"runtime"
	"strings"
)

// CurrentPlatform maps Go's operating system names to repository names.
func CurrentPlatform() Platform {
	switch runtime.GOOS {
	case "windows":
		return PlatformWindows
	case "darwin":
		return PlatformMacOS
	case "android":
		return PlatformAndroid
	case "ios":
		return PlatformIOS
	default:
		return Platform(runtime.GOOS)
	}
}

func isSupportedPlatform(platform Platform) bool {
	switch platform {
	case PlatformWindows, PlatformMacOS, PlatformAndroid, PlatformIOS:
		return true
	default:
		return false
	}
}

func platformIn(platforms []Platform, wanted Platform) bool {
	for _, platform := range platforms {
		if platform == wanted {
			return true
		}
	}
	return false
}

func canonicalArchitecture(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "x86_64", "x64", "amd64":
		return "amd64"
	case "arm64", "aarch64", "arm64-v8a":
		return "arm64"
	case "x86", "i386", "i686", "386":
		return "386"
	default:
		return value
	}
}

func architectureMatches(requested, current string) bool {
	requested = canonicalArchitecture(requested)
	current = canonicalArchitecture(current)
	return requested == "universal" || requested == current
}
