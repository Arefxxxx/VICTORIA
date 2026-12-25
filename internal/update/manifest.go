package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

// decodeJSONStrict rejects unknown fields and trailing JSON values. The
// schemas are the publication contract; the Go decoder enforces it locally too.
func decodeJSONStrict(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values are not allowed")
		}
		return err
	}
	return nil
}

func (m *Manager) loadManifest(ctx context.Context) (Manifest, error) {
	if m.repository == nil {
		return Manifest{}, fmt.Errorf("central update repository is not configured")
	}
	if !m.trust.metadataReady() {
		return Manifest{}, fmt.Errorf("trusted manifest public key is not configured")
	}
	data, err := m.repository.ReadManifest(ctx)
	if err != nil {
		return Manifest{}, err
	}
	if int64(len(data)) > m.maxManifestBytes {
		return Manifest{}, fmt.Errorf("central update manifest exceeds the size limit")
	}
	var envelope struct {
		Payload   json.RawMessage `json:"payload"`
		Signature Signature       `json:"signature"`
	}
	if err := decodeJSONStrict(data, &envelope); err != nil {
		return Manifest{}, fmt.Errorf("central update manifest is not valid JSON: %w", err)
	}
	if len(envelope.Payload) == 0 {
		return Manifest{}, fmt.Errorf("central update manifest has no signed payload")
	}
	message := envelope.Payload
	algorithm := envelope.Signature.Algorithm
	if algorithm == AlgorithmEd25519SHA256 {
		digest := sha256.Sum256(envelope.Payload)
		message = digest[:]
	} else if algorithm != AlgorithmEd25519 {
		return Manifest{}, fmt.Errorf("central update manifest signature algorithm %q is not accepted", algorithm)
	}
	if err := verifySignature(m.trust.metadataKey, m.trust.metadataKeyID, envelope.Signature, message, algorithm); err != nil {
		return Manifest{}, fmt.Errorf("central update manifest verification failed: %w", err)
	}
	var manifest Manifest
	if err := decodeJSONStrict(envelope.Payload, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("central update payload is invalid: %w", err)
	}
	if err := validateManifest(&manifest); err != nil {
		return Manifest{}, err
	}
	sort.Slice(manifest.Releases, func(i, j int) bool {
		left, _ := ParseVersion(manifest.Releases[i].Version)
		right, _ := ParseVersion(manifest.Releases[j].Version)
		return CompareVersions(left, right) > 0
	})
	return manifest, nil
}

func validateManifest(manifest *Manifest) error {
	if manifest.SchemaVersion != 1 {
		return fmt.Errorf("unsupported update manifest schema version %d", manifest.SchemaVersion)
	}
	if manifest.Releases == nil {
		return fmt.Errorf("releases must be an array")
	}
	seen := make(map[string]struct{}, len(manifest.Releases))
	for index := range manifest.Releases {
		release := &manifest.Releases[index]
		if err := validateRelease(*release); err != nil {
			return fmt.Errorf("release %q: %w", release.Version, err)
		}
		version, _ := ParseVersion(release.Version)
		key := version.String()
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate update version %s", key)
		}
		seen[key] = struct{}{}
	}
	return nil
}

func validateRelease(release Release) error {
	version, err := ParseManifestVersion(release.Version)
	if err != nil {
		return err
	}
	if _, err := time.Parse(time.RFC3339, release.ReleaseDate); err != nil {
		return fmt.Errorf("releaseDate must be RFC3339: %w", err)
	}
	switch release.Kind {
	case "release", "patch", "bugfix", "security":
	default:
		return fmt.Errorf("unsupported release kind %q", release.Kind)
	}
	if release.BaseVersion != "" {
		base, err := ParseManifestVersion(release.BaseVersion)
		if err != nil {
			return fmt.Errorf("baseVersion: %w", err)
		}
		if CompareVersions(base, version) >= 0 {
			return fmt.Errorf("baseVersion must be older than version")
		}
	} else if release.Kind == "patch" {
		return fmt.Errorf("patch releases require baseVersion")
	}
	if len(release.SupportedPlatforms) == 0 {
		return fmt.Errorf("supportedPlatforms must not be empty")
	}
	platforms := make(map[Platform]struct{}, len(release.SupportedPlatforms))
	for _, platform := range release.SupportedPlatforms {
		if !isSupportedPlatform(platform) {
			return fmt.Errorf("unsupported platform %q", platform)
		}
		if _, exists := platforms[platform]; exists {
			return fmt.Errorf("duplicate platform %q", platform)
		}
		platforms[platform] = struct{}{}
	}
	if strings.TrimSpace(release.Changelog) == "" {
		return fmt.Errorf("changelog must not be empty")
	}
	minimum, err := ParseManifestVersion(release.Compatibility.MinimumSupportedVersion)
	if err != nil {
		return fmt.Errorf("minimumSupportedVersion: %w", err)
	}
	if release.Compatibility.MaximumSupportedVersion != "" {
		maximum, err := ParseManifestVersion(release.Compatibility.MaximumSupportedVersion)
		if err != nil {
			return fmt.Errorf("maximumSupportedVersion: %w", err)
		}
		if CompareVersions(minimum, maximum) > 0 {
			return fmt.Errorf("compatibility range is inverted")
		}
	}
	if len(release.Packages) == 0 {
		return fmt.Errorf("packages must not be empty")
	}
	packageKeys := make(map[string]struct{}, len(release.Packages))
	for _, pkg := range release.Packages {
		if err := validatePackage(pkg); err != nil {
			return err
		}
		if !platformIn(release.SupportedPlatforms, pkg.Platform) {
			return fmt.Errorf("package platform %q is not listed in supportedPlatforms", pkg.Platform)
		}
		key := string(pkg.Platform) + "\x00" + canonicalArchitecture(pkg.Architecture)
		if _, exists := packageKeys[key]; exists {
			return fmt.Errorf("release has ambiguous duplicate packages for %s/%s", pkg.Platform, pkg.Architecture)
		}
		packageKeys[key] = struct{}{}
	}
	if release.Rollback != nil && release.Rollback.PreviousVersion != "" {
		previous, err := ParseManifestVersion(release.Rollback.PreviousVersion)
		if err != nil {
			return fmt.Errorf("rollback previousVersion: %w", err)
		}
		if CompareVersions(previous, version) >= 0 {
			return fmt.Errorf("rollback previousVersion must be older than version")
		}
	} else if release.Rollback != nil {
		return fmt.Errorf("rollback previousVersion must not be empty")
	}
	return nil
}

func validatePackage(pkg Package) error {
	if !isSupportedPlatform(pkg.Platform) {
		return fmt.Errorf("package has unsupported platform %q", pkg.Platform)
	}
	if strings.TrimSpace(pkg.Architecture) == "" || strings.TrimSpace(pkg.Kind) == "" {
		return fmt.Errorf("package architecture and kind must not be empty")
	}
	if pkg.FileName == "" || pkg.FileName == "." || pkg.FileName == ".." || strings.ContainsAny(pkg.FileName, "/\\") {
		return fmt.Errorf("package fileName must be a plain filename")
	}
	for _, character := range pkg.FileName {
		if character < 0x20 || character == 0x7f {
			return fmt.Errorf("package fileName contains a control character")
		}
	}
	hasURL := strings.TrimSpace(pkg.URL) != ""
	hasPath := strings.TrimSpace(pkg.Path) != ""
	if hasURL == hasPath {
		return fmt.Errorf("package requires exactly one of URL or path")
	}
	if pkg.Size <= 0 {
		return fmt.Errorf("package size must be positive")
	}
	if !validSHA256(pkg.SHA256) {
		return fmt.Errorf("package SHA-256 must contain 64 hexadecimal characters")
	}
	if pkg.Signature.KeyID == "" || pkg.Signature.Value == "" {
		return fmt.Errorf("package signature keyId and value are required")
	}
	if !validSignatureValue(pkg.Signature.Value) {
		return fmt.Errorf("package signature must be a base64-encoded Ed25519 signature")
	}
	if pkg.Signature.Algorithm != AlgorithmEd25519SHA256 {
		return fmt.Errorf("package signature algorithm must be %q", AlgorithmEd25519SHA256)
	}
	return nil
}

func (m *Manager) ensureReleasesLoaded(ctx context.Context) error {
	m.mu.Lock()
	loaded := m.releasesLoaded
	m.mu.Unlock()
	if loaded {
		return nil
	}
	manifest, err := m.loadManifest(ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.releasesLoaded {
		m.releases = cloneReleases(manifest.Releases)
		m.releasesLoaded = true
		m.snapshot.Releases = releaseSummaries(manifest.Releases)
		m.refreshAvailabilityLocked()
	}
	return nil
}

func (m *Manager) selectPackageForVersion(ctx context.Context, version string) (Release, Package, error) {
	if err := m.ensureReleasesLoaded(ctx); err != nil {
		return Release{}, Package{}, err
	}
	target, err := ParseVersion(version)
	if err != nil {
		return Release{}, Package{}, err
	}
	m.mu.Lock()
	releases := cloneReleases(m.releases)
	m.mu.Unlock()
	for _, release := range releases {
		candidate, _ := ParseVersion(release.Version)
		if CompareVersions(candidate, target) != 0 {
			continue
		}
		pkg, err := m.selectPackage(release, m.platform, m.architecture)
		if err != nil {
			return Release{}, Package{}, err
		}
		return cloneRelease(release), pkg, nil
	}
	return Release{}, Package{}, fmt.Errorf("update version %s is not registered in the central repository", target.String())
}

func (m *Manager) selectPackage(release Release, platform Platform, architecture string) (Package, error) {
	var exact, universal []Package
	for _, pkg := range release.Packages {
		if pkg.Platform != platform || !architectureMatches(pkg.Architecture, architecture) {
			continue
		}
		if canonicalArchitecture(pkg.Architecture) == "universal" {
			universal = append(universal, pkg)
		} else {
			exact = append(exact, pkg)
		}
	}
	if len(exact) > 1 || len(universal) > 1 {
		return Package{}, fmt.Errorf("release %s has ambiguous compatible packages", release.Version)
	}
	if len(exact) == 1 {
		return exact[0], nil
	}
	if len(universal) == 1 {
		return universal[0], nil
	}
	return Package{}, fmt.Errorf("release %s has no package for %s/%s", release.Version, platform, architecture)
}

// releaseMatchesCurrentLocked is called with m.mu held. Patches apply only to
// their declared base, while other releases use the compatibility range.
func (m *Manager) releaseMatchesCurrentLocked(release Release) bool {
	if !platformIn(release.SupportedPlatforms, m.platform) || !m.versionCompatibleLocked(release.Compatibility) {
		return false
	}
	if release.Kind == "patch" {
		base, err := ParseVersion(release.BaseVersion)
		return err == nil && CompareVersions(base, m.currentVersion) == 0
	}
	return true
}

func (m *Manager) releaseMatchesCurrent(release Release) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.releaseMatchesCurrentLocked(release)
}

// releaseCompatibleLocked is called with m.mu held.
func (m *Manager) releaseCompatibleLocked(release Release) bool {
	if !m.releaseMatchesCurrentLocked(release) {
		return false
	}
	_, err := m.selectPackage(release, m.platform, m.architecture)
	return err == nil
}

// versionCompatibleLocked is called with m.mu held.
func (m *Manager) versionCompatibleLocked(compatibility Compatibility) bool {
	minimum, err := ParseVersion(compatibility.MinimumSupportedVersion)
	if err != nil || CompareVersions(m.currentVersion, minimum) < 0 {
		return false
	}
	if compatibility.MaximumSupportedVersion != "" {
		maximum, err := ParseVersion(compatibility.MaximumSupportedVersion)
		if err != nil || CompareVersions(m.currentVersion, maximum) > 0 {
			return false
		}
	}
	return true
}

func (m *Manager) refreshAvailabilityLocked() {
	m.snapshot.CurrentVersion = m.currentVersion.String()
	m.snapshot.Checked = m.releasesLoaded
	m.snapshot.UpdateAvailable = false
	m.snapshot.LatestVersion = ""
	m.snapshot.ReleaseNotes = ""
	m.snapshot.RollbackAvailable = m.rollbackTargetLocked() != ""
	if !m.releasesLoaded {
		m.snapshot.Status = "Check the central update repository for compatible releases."
		return
	}
	for _, release := range m.releases {
		if !m.releaseCompatibleLocked(release) {
			continue
		}
		version, _ := ParseVersion(release.Version)
		if m.snapshot.LatestVersion == "" {
			m.snapshot.LatestVersion = version.String()
			m.snapshot.ReleaseNotes = release.Changelog
		}
		if CompareVersions(version, m.currentVersion) > 0 {
			m.snapshot.UpdateAvailable = true
			m.snapshot.Status = "Update available: " + version.String()
			return
		}
		m.snapshot.Status = "VICTORIA is up to date"
		return
	}
	m.snapshot.Status = "No compatible release is registered for this platform and installed version."
}
