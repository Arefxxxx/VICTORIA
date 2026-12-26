package update

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const maxHistoryBytes int64 = 16 << 20

func (m *Manager) loadHistory() error {
	info, err := os.Lstat(m.historyPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("could not inspect update history: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("update history must be a regular file, not a symlink or directory")
	}
	file, err := os.Open(m.historyPath)
	if err != nil {
		return fmt.Errorf("could not open update history: %w", err)
	}
	defer file.Close()
	data, err := readLimited(file, maxHistoryBytes)
	if err != nil {
		return fmt.Errorf("could not read update history: %w", err)
	}
	var entries []HistoryEntry
	if err := decodeJSONStrict(data, &entries); err != nil {
		return fmt.Errorf("update history is invalid JSON: %w", err)
	}
	if entries == nil {
		return fmt.Errorf("update history must be an array")
	}
	if err := validateHistory(entries); err != nil {
		return fmt.Errorf("update history is invalid: %w", err)
	}
	m.historyMu.Lock()
	m.history = entries
	m.historyMu.Unlock()
	return nil
}

func (m *Manager) recordHistory(entry HistoryEntry) error {
	// Lock order is mu then historyMu everywhere both are needed. Callbacks are
	// always made after both locks have been released.
	m.mu.Lock()
	m.historyMu.Lock()
	if entry.ID == "" {
		m.nextID++
		entry.ID = fmt.Sprintf("%d-%d", time.Now().UTC().UnixNano(), m.nextID)
	}
	if entry.StartedAt.IsZero() {
		entry.StartedAt = time.Now().UTC()
	}
	if entry.CompletedAt.IsZero() {
		entry.CompletedAt = time.Now().UTC()
	}
	if entry.Rollback != nil {
		// PackagePath is an applier-owned filesystem reference, not trusted
		// local history data. Keep the version/timestamp and discard the path.
		rollback := *entry.Rollback
		rollback.PackagePath = ""
		entry.Rollback = &rollback
	}
	if err := validateHistory([]HistoryEntry{entry}); err != nil {
		m.historyMu.Unlock()
		m.mu.Unlock()
		m.notify()
		return fmt.Errorf("could not record update history: %w", err)
	}
	previousHistory := m.history
	m.history = append(m.history, entry)
	m.snapshot.History = cloneHistory(m.history)
	m.snapshot.RollbackAvailable = m.rollbackAvailableFromHistoryLocked(m.history)
	if m.historyPath != "" {
		if err := m.persistHistoryLocked(); err != nil {
			m.history = previousHistory
			m.snapshot.History = cloneHistory(previousHistory)
			m.snapshot.RollbackAvailable = m.rollbackAvailableFromHistoryLocked(previousHistory)
			m.historyMu.Unlock()
			m.mu.Unlock()
			m.notify()
			return err
		}
	}
	m.historyMu.Unlock()
	m.mu.Unlock()
	m.notify()
	return nil
}

// persistHistoryLocked writes a new file and renames it atomically where the
// host supports it. The caller holds historyMu.
func (m *Manager) persistHistoryLocked() error {
	directory := filepath.Dir(m.historyPath)
	if directory != "." {
		if err := os.MkdirAll(directory, 0700); err != nil {
			return fmt.Errorf("could not create update history directory: %w", err)
		}
	}
	file, err := os.CreateTemp(directory, ".update-history-")
	if err != nil {
		return fmt.Errorf("could not create update history: %w", err)
	}
	temporary := file.Name()
	closed := false
	defer func() {
		if !closed {
			_ = file.Close()
		}
		if temporary != "" {
			_ = os.Remove(temporary)
		}
	}()
	if err := file.Chmod(0600); err != nil {
		return fmt.Errorf("could not protect update history: %w", err)
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(m.history); err != nil {
		return fmt.Errorf("could not encode update history: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("could not flush update history: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("could not close update history: %w", err)
	}
	closed = true
	if err := os.Rename(temporary, m.historyPath); err != nil {
		return fmt.Errorf("could not replace update history atomically: %w", err)
	}
	temporary = ""
	return nil
}

func rollbackTargetFromHistory(entries []HistoryEntry, current string) string {
	for index := len(entries) - 1; index >= 0; index-- {
		entry := entries[index]
		if entry.Status == HistoryInstalled && entry.Rollback != nil && sameVersion(entry.ToVersion, current) && entry.Rollback.PreviousVersion != "" {
			return entry.Rollback.PreviousVersion
		}
	}
	return ""
}

// rollbackAvailableFromHistoryLocked is called with both locks held.
func (m *Manager) rollbackAvailableFromHistoryLocked(entries []HistoryEntry) bool {
	current := m.currentVersion.String()
	return rollbackTargetFromHistory(entries, current) != "" || m.signedRollbackTargetLocked(current) != ""
}

// signedRollbackTargetLocked returns the target authorized by the currently
// installed release's signed metadata. m.mu must be held.
func (m *Manager) signedRollbackTargetLocked(from string) string {
	for _, release := range m.releases {
		if sameVersion(release.Version, from) && release.Rollback != nil && release.Rollback.PreviousVersion != "" {
			return release.Rollback.PreviousVersion
		}
	}
	return ""
}

// rollbackTargetLocked is called with m.mu held. Lock order is mu then
// historyMu; signed metadata is already protected by m.mu.
func (m *Manager) rollbackTargetLocked() string {
	current := m.currentVersion.String()
	m.historyMu.Lock()
	entries := cloneHistory(m.history)
	m.historyMu.Unlock()
	if target := rollbackTargetFromHistory(entries, current); target != "" {
		return target
	}
	return m.signedRollbackTargetLocked(current)
}

func (m *Manager) previousVersion(ctx context.Context) (string, error) {
	m.mu.Lock()
	target := m.rollbackTargetLocked()
	m.mu.Unlock()
	if target != "" {
		return target, nil
	}
	// Signed-only rollback metadata may not have been loaded yet. History is
	// checked first so offline rollback still works without a repository.
	if err := m.ensureReleasesLoaded(ctx); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if target := m.rollbackTargetLocked(); target != "" {
		return target, nil
	}
	return "", fmt.Errorf("no verified rollback target is available for the installed version")
}

func (m *Manager) rollbackInfo(target, from string) (RollbackInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.historyMu.Lock()
	entries := cloneHistory(m.history)
	m.historyMu.Unlock()
	for index := len(entries) - 1; index >= 0; index-- {
		entry := entries[index]
		if entry.Status == HistoryInstalled && sameVersion(entry.ToVersion, from) && entry.Rollback != nil && sameVersion(entry.Rollback.PreviousVersion, target) {
			return *entry.Rollback, nil
		}
	}
	// Rollback metadata on the current release authorizes restoration of its
	// previous version. The target package is verified separately by preparePackage.
	for _, currentRelease := range m.releases {
		if sameVersion(currentRelease.Version, from) && currentRelease.Rollback != nil && sameVersion(currentRelease.Rollback.PreviousVersion, target) {
			return *currentRelease.Rollback, nil
		}
	}
	return RollbackInfo{}, fmt.Errorf("no verified rollback information connects %s to %s", from, target)
}

func validateHistory(entries []HistoryEntry) error {
	for index, entry := range entries {
		if _, err := ParseVersion(entry.Version); err != nil {
			return fmt.Errorf("entry %d has an invalid version: %w", index, err)
		}
		if entry.FromVersion != "" {
			if _, err := ParseVersion(entry.FromVersion); err != nil {
				return fmt.Errorf("entry %d has an invalid fromVersion: %w", index, err)
			}
		}
		if _, err := ParseVersion(entry.ToVersion); err != nil {
			return fmt.Errorf("entry %d has an invalid toVersion: %w", index, err)
		}
		switch entry.Status {
		case HistoryDownloaded, HistoryInstalled, HistoryFailed, HistoryRolledBack:
		default:
			return fmt.Errorf("entry %d has an unsupported status %q", index, entry.Status)
		}
		if entry.Platform != "" && !isSupportedPlatform(entry.Platform) {
			return fmt.Errorf("entry %d has an unsupported platform %q", index, entry.Platform)
		}
		if entry.PackageSHA256 != "" && !validSHA256(entry.PackageSHA256) {
			return fmt.Errorf("entry %d has an invalid package SHA-256", index)
		}
		if entry.Rollback != nil {
			if entry.Rollback.PackagePath != "" {
				return fmt.Errorf("entry %d contains an untrusted rollback package path", index)
			}
			if entry.Rollback.PreviousVersion != "" {
				if _, err := ParseVersion(entry.Rollback.PreviousVersion); err != nil {
					return fmt.Errorf("entry %d has an invalid rollback version: %w", index, err)
				}
			}
		}
	}
	return nil
}

func sameVersion(left, right string) bool {
	leftVersion, leftErr := ParseVersion(left)
	rightVersion, rightErr := ParseVersion(right)
	return leftErr == nil && rightErr == nil && CompareVersions(leftVersion, rightVersion) == 0
}
