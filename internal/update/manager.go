package update

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// TrustConfig contains public verification keys only. Private signing keys
// must never be placed in this configuration or in the central repository.
type TrustConfig struct {
	MetadataKeyID     string `json:"metadataKeyId"`
	MetadataPublicKey string `json:"metadataPublicKey"`
	PackageKeyID      string `json:"packageKeyId"`
	PackagePublicKey  string `json:"packagePublicKey"`
}

// Config configures one manager. Repository and Applier are interfaces so
// platform hosts can supply validated integrations without changing the core.
type Config struct {
	CurrentVersion  string
	Repository      Repository
	RepositoryURL   string
	LocalRoot       string
	Trust           TrustConfig
	Applier         Applier
	HistoryPath     string
	StagingRoot     string
	Platform        Platform
	Architecture    string
	MaxManifestBytes int64
	MaxPackageBytes  int64
}

// DefaultConfig returns a manager configuration with no network repository,
// no trusted keys, and no installer. Those capabilities must be explicitly
// configured; the zero value cannot silently trust or execute updates.
func DefaultConfig(currentVersion string) Config {
	historyPath := ""
	if directory, err := os.UserConfigDir(); err == nil {
		historyPath = filepath.Join(directory, "VICTORIA", "update-history.json")
	}
	return Config{
		CurrentVersion:  currentVersion,
		HistoryPath:     historyPath,
		MaxManifestBytes: DefaultMaxManifestBytes,
		MaxPackageBytes:  DefaultMaxPackageBytes,
	}
}

type trustKeys struct {
	metadataKeyID     string
	metadataKey       ed25519.PublicKey
	packageKeyID      string
	packageKey        ed25519.PublicKey
}

func (t trustKeys) metadataReady() bool {
	return len(t.metadataKey) == ed25519.PublicKeySize
}

func (t trustKeys) packageReady() bool {
	return len(t.packageKey) == ed25519.PublicKeySize
}

func (t trustKeys) complete() bool {
	return t.metadataReady() && t.packageReady()
}

type stagedPackage struct {
	key     string
	release Release
	pkg     Package
	path    string
	dir     string
}

// Manager coordinates signed metadata, verified downloads, history, and the
// platform applier. It never executes a package itself.
type Manager struct {
	mu        sync.Mutex
	historyMu sync.Mutex

	callback       func(Snapshot)
	snapshot       Snapshot
	currentVersion Version
	repository     Repository
	applier        Applier
	trust          trustKeys
	platform       Platform
	architecture   string
	historyPath    string
	stagingRoot    string
	history        []HistoryEntry
	releases       []Release
	releasesLoaded bool
	staged         map[string]stagedPackage

	busy               bool
	closed             bool
	operation          uint64
	cancel             context.CancelFunc
	lastProgressNotify int64
	nextID             uint64
	maxManifestBytes   int64
	maxPackageBytes    int64
}

// NewManager constructs an update manager without starting network activity.
func NewManager(config Config) (*Manager, error) {
	current, err := ParseVersion(config.CurrentVersion)
	if err != nil {
		return nil, fmt.Errorf("installed version is invalid: %w", err)
	}
	if config.Repository != nil && (config.RepositoryURL != "" || config.LocalRoot != "") {
		return nil, fmt.Errorf("configure exactly one update repository transport")
	}
	if config.RepositoryURL != "" && config.LocalRoot != "" {
		return nil, fmt.Errorf("configure either an HTTPS repository or a local repository, not both")
	}
	maximumManifest := config.MaxManifestBytes
	if maximumManifest == 0 {
		maximumManifest = DefaultMaxManifestBytes
	}
	maximumPackage := config.MaxPackageBytes
	if maximumPackage == 0 {
		maximumPackage = DefaultMaxPackageBytes
	}
	if maximumManifest < 1 || maximumPackage < 1 {
		return nil, fmt.Errorf("update size limits must be positive")
	}

	var repository Repository = config.Repository
	if config.LocalRoot != "" {
		repository, err = NewLocalRepository(config.LocalRoot)
		if err != nil {
			return nil, err
		}
	}
	if config.RepositoryURL != "" {
		repository, err = NewHTTPRepository(config.RepositoryURL, nil)
		if err != nil {
			return nil, err
		}
	}
	switch transport := repository.(type) {
	case *HTTPRepository:
		transport.maxManifestBytes = maximumManifest
	case *LocalRepository:
		transport.maxManifestBytes = maximumManifest
	}
	trust, err := parseTrust(config.Trust)
	if err != nil {
		return nil, err
	}
	platform := config.Platform
	if platform == "" {
		platform = CurrentPlatform()
	}
	architecture := config.Architecture
	if architecture == "" {
		architecture = runtime.GOARCH
	}
	stagingRoot := config.StagingRoot
	if stagingRoot == "" {
		stagingRoot = filepath.Join("update-repository", ".staging")
	}
	manager := &Manager{
		currentVersion:   current,
		repository:       repository,
		applier:          config.Applier,
		trust:            trust,
		platform:         platform,
		architecture:     architecture,
		historyPath:      config.HistoryPath,
		stagingRoot:      stagingRoot,
		staged:           make(map[string]stagedPackage),
		maxManifestBytes: maximumManifest,
		maxPackageBytes:  maximumPackage,
	}
	historyWarning := ""
	if config.HistoryPath != "" {
		if err := manager.loadHistory(); err != nil {
			historyWarning = err.Error()
			// Preserve the unreadable file and never overwrite it with a new
			// in-memory-only history. The rest of the application can still run.
			manager.historyPath = ""
		}
	}
	status := "Ready to check for updates."
	if repository == nil {
		status = "Central update repository is not configured; no network request was made."
	} else if !trust.complete() {
		status = "Trusted update public keys are not configured."
	} else if config.Applier == nil {
		status += " Platform installation is not configured."
	}
	if historyWarning != "" {
		status = "Persistent update history and prior rollback data are disabled. " + status
	}
	manager.snapshot = Snapshot{
		CurrentVersion:      current.String(),
		Status:              status,
		History:             cloneHistory(manager.history),
		HistoryError:        historyWarning,
		RepositoryConfigured: repository != nil,
		TrustConfigured:     trust.complete(),
		InstallerAvailable:  config.Applier != nil,
	}
	manager.mu.Lock()
	manager.snapshot.RollbackAvailable = manager.rollbackTargetLocked() != ""
	manager.mu.Unlock()
	return manager, nil
}

func parseTrust(config TrustConfig) (trustKeys, error) {
	var result trustKeys
	if config.MetadataKeyID != "" || config.MetadataPublicKey != "" {
		if config.MetadataKeyID == "" || config.MetadataPublicKey == "" {
			return result, fmt.Errorf("metadata key ID and public key must be supplied together")
		}
		key, err := decodePublicKey(config.MetadataPublicKey)
		if err != nil {
			return result, fmt.Errorf("metadata public key: %w", err)
		}
		result.metadataKeyID = config.MetadataKeyID
		result.metadataKey = key
	}
	if config.PackageKeyID != "" || config.PackagePublicKey != "" {
		if config.PackageKeyID == "" || config.PackagePublicKey == "" {
			return result, fmt.Errorf("package key ID and public key must be supplied together")
		}
		key, err := decodePublicKey(config.PackagePublicKey)
		if err != nil {
			return result, fmt.Errorf("package public key: %w", err)
		}
		result.packageKeyID = config.PackageKeyID
		result.packageKey = key
	}
	return result, nil
}

func (m *Manager) installedVersion() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.currentVersion.String()
}

// Snapshot returns a deep-enough copy for safe UI rendering.
func (m *Manager) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshot.Clone()
}

// SetOnChange registers a callback and immediately supplies the current state.
func (m *Manager) SetOnChange(callback func(Snapshot)) {
	m.mu.Lock()
	m.callback = callback
	snapshot := m.snapshot.Clone()
	m.mu.Unlock()
	if callback != nil {
		callback(snapshot)
	}
}

func (m *Manager) notify() {
	m.mu.Lock()
	callback := m.callback
	snapshot := m.snapshot.Clone()
	m.mu.Unlock()
	if callback != nil {
		callback(snapshot)
	}
}

func (m *Manager) begin(ctx context.Context, operation, status string) (context.Context, uint64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, 0, fmt.Errorf("update manager is closed")
	}
	if m.busy {
		m.mu.Unlock()
		return nil, 0, fmt.Errorf("another update operation is already active")
	}
	operationContext, cancel := context.WithCancel(ctx)
	m.operation++
	identifier := m.operation
	m.busy = true
	m.cancel = cancel
	m.lastProgressNotify = 0
	m.snapshot.Busy = true
	m.snapshot.Operation = operation
	m.snapshot.Downloading = false
	m.snapshot.Installing = false
	m.snapshot.RollingBack = false
	m.snapshot.Progress = 0
	m.snapshot.DownloadedBytes = 0
	m.snapshot.TotalBytes = 0
	m.snapshot.Error = ""
	m.snapshot.Status = status
	m.mu.Unlock()
	m.notify()
	return operationContext, identifier, nil
}

func (m *Manager) finish() {
	m.mu.Lock()
	m.busy = false
	m.cancel = nil
	m.snapshot.Busy = false
	m.snapshot.Operation = ""
	m.snapshot.Downloading = false
	m.snapshot.Installing = false
	m.snapshot.RollingBack = false
	m.mu.Unlock()
	m.notify()
}

func (m *Manager) setError(err error) {
	if err == nil {
		return
	}
	m.mu.Lock()
	m.snapshot.Error = err.Error()
	finalized := strings.HasPrefix(m.snapshot.Status, "Installed ") || strings.HasPrefix(m.snapshot.Status, "Rolled back to ")
	if !finalized {
		m.snapshot.Status = "Update operation failed"
	}
	m.mu.Unlock()
	m.notify()
}

// Cancel requests cancellation of the active operation. It does not undo an
// installation that has already completed.
func (m *Manager) Cancel() {
	m.mu.Lock()
	cancel := m.cancel
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Close cancels active work and removes only manager-created staging folders.
// It never removes releases, history, installers, or user data.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	if m.cancel != nil {
		m.cancel()
	}
	folders := make([]string, 0, len(m.staged))
	for _, staged := range m.staged {
		folders = append(folders, staged.dir)
	}
	m.staged = make(map[string]stagedPackage)
	m.callback = nil
	m.snapshot.Busy = false
	m.snapshot.Operation = ""
	m.snapshot.Status = "Update manager closed; staged packages were discarded."
	m.mu.Unlock()
	for _, folder := range folders {
		if folder != "" {
			_ = os.RemoveAll(folder)
		}
	}
}

// CheckForUpdates verifies the signed manifest and selects the newest release
// compatible with this installation and platform. It never downloads a package.
func (m *Manager) CheckForUpdates(ctx context.Context) (err error) {
	operationContext, _, err := m.begin(ctx, "check", "Checking the central update repository…")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			m.setError(err)
		}
		m.finish()
	}()
	manifest, err := m.loadManifest(operationContext)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return fmt.Errorf("update manager is closed")
	}
	m.releases = cloneReleases(manifest.Releases)
	m.releasesLoaded = true
	m.snapshot.Releases = releaseSummaries(manifest.Releases)
	m.refreshAvailabilityLocked()
	m.mu.Unlock()
	m.notify()
	return nil
}

// Download selects, downloads, checksum-verifies, and signature-verifies one
// compatible package. It stages the package without executing it.
func (m *Manager) Download(ctx context.Context, version string) (result DownloadResult, err error) {
	started := time.Now().UTC()
	operationContext, identifier, err := m.begin(ctx, "download", "Downloading and verifying update package…")
	if err != nil {
		return result, err
	}
	from := m.installedVersion()
	defer func() {
		if err != nil {
			m.setError(err)
		}
		m.finish()
	}()
	m.mu.Lock()
	m.snapshot.Downloading = true
	m.mu.Unlock()
	release, pkg, staged, err := m.preparePackage(operationContext, identifier, version, true)
	if err != nil {
		return result, err
	}
	result = DownloadResult{Release: cloneRelease(release), Package: pkg, Path: staged.path}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		_ = os.RemoveAll(staged.dir)
		return result, fmt.Errorf("update manager is closed")
	}
	m.staged[staged.key] = staged
	m.snapshot.StagedVersion = release.Version
	m.snapshot.ReleaseNotes = release.Changelog
	m.snapshot.TotalBytes = pkg.Size
	m.snapshot.DownloadedBytes = pkg.Size
	m.snapshot.Progress = 1
	m.snapshot.Status = "Package downloaded and verified; installation has not started."
	m.mu.Unlock()
	m.notify()
	entry := HistoryEntry{
		Version: release.Version, FromVersion: from, ToVersion: release.Version,
		Platform: pkg.Platform, Status: HistoryDownloaded, StartedAt: started,
		CompletedAt: time.Now().UTC(), PackageSHA256: pkg.SHA256,
	}
	if err = m.recordHistory(entry); err != nil {
		return result, err
	}
	return result, nil
}

// Install installs a previously verified staged package, or downloads and
// verifies it first when necessary. A nil Applier is an explicit security gate.
func (m *Manager) Install(ctx context.Context, version string) (err error) {
	started := time.Now().UTC()
	operationContext, identifier, err := m.begin(ctx, "install", "Installing verified update package…")
	if err != nil {
		return err
	}
	from := m.installedVersion()
	defer func() {
		if err != nil {
			m.setError(err)
		}
		m.finish()
	}()
	if m.applier == nil {
		return fmt.Errorf("no validated platform installer is configured; the package was not installed")
	}
	m.mu.Lock()
	m.snapshot.Installing = true
	m.mu.Unlock()
	release, pkg, staged, err := m.preparePackage(operationContext, identifier, version, true)
	if err != nil {
		return err
	}
	if err := m.verifyStagedForOperation(staged); err != nil {
		return err
	}
	rollback, installErr := m.applier.Install(operationContext, pkg, staged.path)
	if installErr != nil {
		entry := HistoryEntry{
			Version: release.Version, FromVersion: from, ToVersion: release.Version,
			Platform: pkg.Platform, Status: HistoryFailed, StartedAt: started,
			CompletedAt: time.Now().UTC(), Error: installErr.Error(), PackageSHA256: pkg.SHA256,
		}
		if historyErr := m.recordHistory(entry); historyErr != nil {
			return fmt.Errorf("installation failed: %v; history recording failed: %w", installErr, historyErr)
		}
		return installErr
	}
	target, parseErr := ParseVersion(release.Version)
	if parseErr != nil {
		return parseErr
	}
	m.mu.Lock()
	m.currentVersion = target
	delete(m.staged, staged.key)
	m.snapshot.StagedVersion = ""
	m.refreshAvailabilityLocked()
	m.snapshot.Status = "Installed " + target.String() + " successfully."
	m.snapshot.Progress = 1
	m.mu.Unlock()
	m.notify()
	_ = os.RemoveAll(staged.dir)
	entry := HistoryEntry{
		Version: release.Version, FromVersion: from, ToVersion: release.Version,
		Platform: pkg.Platform, Status: HistoryInstalled, StartedAt: started,
		CompletedAt: time.Now().UTC(), PackageSHA256: pkg.SHA256, Rollback: &rollback,
	}
	if err = m.recordHistory(entry); err != nil {
		return err
	}
	return nil
}

// Rollback restores a verified earlier release through the platform applier.
// If targetVersion is empty, the verified history or current release's signed
// rollback target is used.
func (m *Manager) Rollback(ctx context.Context, targetVersion string) (err error) {
	started := time.Now().UTC()
	operationContext, identifier, err := m.begin(ctx, "rollback", "Restoring a verified earlier release…")
	if err != nil {
		return err
	}
	from := m.installedVersion()
	defer func() {
		if err != nil {
			m.setError(err)
		}
		m.finish()
	}()
	if m.applier == nil {
		return fmt.Errorf("no validated platform installer is configured; rollback was not performed")
	}
	target := strings.TrimSpace(targetVersion)
	if target == "" {
		target, err = m.previousVersion(operationContext)
		if err != nil {
			return err
		}
	}
	m.mu.Lock()
	m.snapshot.RollingBack = true
	m.mu.Unlock()
	if err := m.ensureReleasesLoaded(operationContext); err != nil {
		return err
	}
	rollback, err := m.rollbackInfo(target, from)
	if err != nil {
		return err
	}
	release, pkg, staged, err := m.preparePackage(operationContext, identifier, target, false)
	if err != nil {
		return err
	}
	if err := m.verifyStagedForOperation(staged); err != nil {
		return err
	}
	if err = m.applier.Rollback(operationContext, pkg, staged.path, rollback); err != nil {
		entry := HistoryEntry{
			Version: release.Version, FromVersion: from, ToVersion: release.Version,
			Platform: pkg.Platform, Status: HistoryFailed, StartedAt: started,
			CompletedAt: time.Now().UTC(), Error: err.Error(), PackageSHA256: pkg.SHA256,
		}
		if historyErr := m.recordHistory(entry); historyErr != nil {
			return fmt.Errorf("rollback failed: %v; history recording failed: %w", err, historyErr)
		}
		return err
	}
	targetParsed, parseErr := ParseVersion(release.Version)
	if parseErr != nil {
		return parseErr
	}
	m.mu.Lock()
	m.currentVersion = targetParsed
	delete(m.staged, staged.key)
	m.snapshot.StagedVersion = ""
	m.refreshAvailabilityLocked()
	m.snapshot.Status = "Rolled back to " + targetParsed.String() + " successfully."
	m.mu.Unlock()
	m.notify()
	_ = os.RemoveAll(staged.dir)
	entry := HistoryEntry{
		Version: release.Version, FromVersion: from, ToVersion: release.Version,
		Platform: pkg.Platform, Status: HistoryRolledBack, StartedAt: started,
		CompletedAt: time.Now().UTC(), PackageSHA256: pkg.SHA256, Rollback: &rollback,
	}
	if err = m.recordHistory(entry); err != nil {
		return err
	}
	return nil
}

func (m *Manager) setProgress(identifier uint64, downloaded, total int64) {
	m.mu.Lock()
	if !m.busy || m.operation != identifier {
		m.mu.Unlock()
		return
	}
	m.snapshot.DownloadedBytes = downloaded
	m.snapshot.TotalBytes = total
	if total > 0 {
		m.snapshot.Progress = float64(downloaded) / float64(total)
		if m.snapshot.Progress > 1 {
			m.snapshot.Progress = 1
		}
	}
	notify := downloaded == total || downloaded-m.lastProgressNotify >= 256*1024
	if notify {
		m.lastProgressNotify = downloaded
	}
	m.mu.Unlock()
	if notify {
		m.notify()
	}
}
