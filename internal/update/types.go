package update

import "time"

// Platform is the canonical platform name used in manifests and packages.
type Platform string

const (
	PlatformWindows Platform = "windows"
	PlatformMacOS   Platform = "macos"
	PlatformAndroid Platform = "android"
	PlatformIOS     Platform = "ios"
)

const (
	AlgorithmEd25519       = "ed25519"
	AlgorithmEd25519SHA256 = "ed25519-sha256"
)

// Signature is a detached signature. Manifest signatures cover either the
// exact payload JSON bytes (ed25519) or its SHA-256 digest (ed25519-sha256).
// Package signatures cover the raw 32-byte SHA-256 digest.
type Signature struct {
	KeyID     string `json:"keyId"`
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

// Compatibility describes the installed versions that may consume a release.
type Compatibility struct {
	MinimumSupportedVersion string `json:"minimumSupportedVersion"`
	MaximumSupportedVersion string `json:"maximumSupportedVersion,omitempty"`
	Notes                   string `json:"notes,omitempty"`
}

// RollbackInfo is returned by a platform applier after a successful install.
// It contains no signing material. PackagePath is applier-owned and is stripped
// before history persistence; local history never supplies an executable path.
type RollbackInfo struct {
	PreviousVersion string    `json:"previousVersion"`
	PackagePath     string    `json:"packagePath,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	Notes           string    `json:"notes,omitempty"`
}

// Package describes one platform/architecture artifact. URL is used by an
// HTTPS repository; Path is used by a local repository. Exactly one transport
// may be selected by the configured repository.
type Package struct {
	Platform     Platform  `json:"platform"`
	Architecture string    `json:"architecture"`
	Kind         string    `json:"kind"`
	FileName     string    `json:"fileName"`
	URL          string    `json:"url,omitempty"`
	Path         string    `json:"path,omitempty"`
	Size         int64     `json:"size"`
	SHA256       string    `json:"sha256"`
	Signature    Signature `json:"signature"`
}

// Release is one release, patch, bug fix, or security update. Kind=patch uses
// BaseVersion to identify the release line being patched.
type Release struct {
	Version           string          `json:"version"`
	ReleaseDate       string          `json:"releaseDate"`
	Kind              string          `json:"kind"`
	BaseVersion       string          `json:"baseVersion,omitempty"`
	SupportedPlatforms []Platform     `json:"supportedPlatforms"`
	Changelog         string          `json:"changelog"`
	Compatibility     Compatibility   `json:"compatibility"`
	Packages          []Package       `json:"packages"`
	Rollback          *RollbackInfo   `json:"rollback,omitempty"`
}

// Manifest is the signed payload stored in manifest/index.json.
type Manifest struct {
	SchemaVersion int       `json:"schemaVersion"`
	Releases      []Release `json:"releases"`
}

// ReleaseSummary is the non-sensitive release information shown by the UI.
type ReleaseSummary struct {
	Version                  string     `json:"version"`
	ReleaseDate              string     `json:"releaseDate"`
	Kind                     string     `json:"kind"`
	Changelog                string     `json:"changelog"`
	SupportedPlatforms       []Platform `json:"supportedPlatforms"`
	MinimumSupportedVersion  string     `json:"minimumSupportedVersion"`
}

// HistoryStatus describes a recorded update operation.
type HistoryStatus string

const (
	HistoryDownloaded  HistoryStatus = "downloaded"
	HistoryInstalled   HistoryStatus = "installed"
	HistoryFailed      HistoryStatus = "failed"
	HistoryRolledBack  HistoryStatus = "rolled_back"
)

// HistoryEntry records one local update operation. It never contains private
// keys or package contents.
type HistoryEntry struct {
	ID           string        `json:"id"`
	Version      string        `json:"version"`
	FromVersion  string        `json:"fromVersion"`
	ToVersion    string        `json:"toVersion"`
	Platform     Platform      `json:"platform"`
	Status       HistoryStatus `json:"status"`
	StartedAt    time.Time     `json:"startedAt"`
	CompletedAt  time.Time     `json:"completedAt"`
	Error        string        `json:"error,omitempty"`
	PackageSHA256 string       `json:"packageSha256,omitempty"`
	Rollback     *RollbackInfo `json:"rollback,omitempty"`
}

// Snapshot is an immutable-by-convention view for Fyne. Call Snapshot rather
// than sharing the manager's mutable state with UI goroutines.
type Snapshot struct {
	CurrentVersion     string          `json:"currentVersion"`
	LatestVersion      string          `json:"latestVersion,omitempty"`
	UpdateAvailable    bool            `json:"updateAvailable"`
	Checked            bool            `json:"checked"`
	Busy               bool            `json:"busy"`
	Operation          string          `json:"operation,omitempty"`
	Downloading        bool            `json:"downloading"`
	Installing         bool            `json:"installing"`
	RollingBack        bool            `json:"rollingBack"`
	Progress           float64         `json:"progress"`
	DownloadedBytes    int64           `json:"downloadedBytes"`
	TotalBytes         int64           `json:"totalBytes"`
	Status             string          `json:"status"`
	Error              string          `json:"error,omitempty"`
	ReleaseNotes       string          `json:"releaseNotes,omitempty"`
	Releases           []ReleaseSummary `json:"releases,omitempty"`
	History            []HistoryEntry  `json:"history,omitempty"`
	HistoryError       string          `json:"historyError,omitempty"`
	StagedVersion      string          `json:"stagedVersion,omitempty"`
	RepositoryConfigured bool          `json:"repositoryConfigured"`
	TrustConfigured    bool            `json:"trustConfigured"`
	InstallerAvailable bool            `json:"installerAvailable"`
	RollbackAvailable  bool            `json:"rollbackAvailable"`
}

// DownloadResult identifies a verified package staged for a later install.
type DownloadResult struct {
	Release Release
	Package Package
	Path    string
}
