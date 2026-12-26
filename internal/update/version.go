package update

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is the strict MAJOR.MINOR.PATCH representation used by the update
// repository. A leading v is accepted for compatibility with release folders;
// prerelease and build suffixes are intentionally not update versions.
type Version struct {
	Major uint64
	Minor uint64
	Patch uint64
}

// ParseVersion parses MAJOR.MINOR.PATCH, optionally prefixed by v.
func ParseVersion(input string) (Version, error) {
	value := strings.TrimSpace(input)
	value = strings.TrimPrefix(value, "v")
	parts := strings.Split(value, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("version %q must use MAJOR.MINOR.PATCH", input)
	}
	values := make([]uint64, 3)
	for index, part := range parts {
		if part == "" || strings.IndexFunc(part, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
			return Version{}, fmt.Errorf("version %q contains a non-numeric component", input)
		}
		if len(part) > 1 && part[0] == '0' {
			return Version{}, fmt.Errorf("version %q contains a leading zero", input)
		}
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return Version{}, fmt.Errorf("version %q is too large: %w", input, err)
		}
		values[index] = number
	}
	return Version{Major: values[0], Minor: values[1], Patch: values[2]}, nil
}

// ParseManifestVersion enforces the stricter on-disk semantic-version form.
func ParseManifestVersion(input string) (Version, error) {
	if input != strings.TrimSpace(input) || strings.HasPrefix(input, "v") {
		return Version{}, fmt.Errorf("manifest version %q must be strict MAJOR.MINOR.PATCH", input)
	}
	return ParseVersion(input)
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// CompareVersions returns -1, 0, or 1 when a is older than, equal to, or newer
// than b respectively.
func CompareVersions(a, b Version) int {
	if a.Major != b.Major {
		if a.Major < b.Major {
			return -1
		}
		return 1
	}
	if a.Minor != b.Minor {
		if a.Minor < b.Minor {
			return -1
		}
		return 1
	}
	if a.Patch != b.Patch {
		if a.Patch < b.Patch {
			return -1
		}
		return 1
	}
	return 0
}
