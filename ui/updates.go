package ui

import (
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	update "github.com/Arefxxxx/VICTORIA/internal/update"
)

// UpdatePanel is the Fyne interface for the central update manager. All update
// actions are explicit user actions; the panel never checks automatically.
type UpdatePanel struct {
	app     fyne.App
	manager *update.Manager

	current      *widget.Label
	latest       *widget.Label
	availability *widget.Label
	status       *widget.Label
	notes        *widget.Label
	releaseHistory *widget.Label
	history      *widget.Label
	progress     *widget.ProgressBar
	check        *widget.Button
	download     *widget.Button
	install      *widget.Button
	rollback     *widget.Button
	cancel       *widget.Button
}

func NewUpdatePanel(application fyne.App, manager *update.Manager) *UpdatePanel {
	panel := &UpdatePanel{app: application, manager: manager}
	panel.current = newLabel("—")
	panel.latest = newLabel("Not checked")
	panel.availability = newLabel("Not checked")
	panel.status = newLabel("Update checks are manual.")
	panel.notes = newLabel("No release notes loaded.")
	panel.releaseHistory = newLabel("No release history loaded.")
	panel.history = newLabel("No update history recorded.")
	panel.progress = widget.NewProgressBar()
	panel.check = widget.NewButton("Check for updates", func() {
		go func() { _ = manager.CheckForUpdates(context.Background()) }()
	})
	panel.download = widget.NewButton("Download & verify", func() {
		go func() {
			snapshot := manager.Snapshot()
			if _, err := manager.Download(context.Background(), snapshot.LatestVersion); err != nil {
				// The manager publishes operation errors through its callback. Also
				// retain errors returned before an operation could start, such as a
				// busy or closed manager, in the panel's existing status view.
				snapshot = manager.Snapshot()
				if snapshot.Error == "" {
					snapshot.Error = err.Error()
				}
				panel.receive(snapshot)
			}
		}()
	})
	panel.install = widget.NewButton("Install update", func() {
		go func() {
			snapshot := manager.Snapshot()
			version := snapshot.StagedVersion
			if version == "" {
				version = snapshot.LatestVersion
			}
			_ = manager.Install(context.Background(), version)
		}()
	})
	panel.rollback = widget.NewButton("Roll back", func() {
		go func() { _ = manager.Rollback(context.Background(), "") }()
	})
	panel.cancel = widget.NewButton("Cancel", manager.Cancel)
	manager.SetOnChange(panel.receive)
	panel.apply(manager.Snapshot())
	return panel
}

func (p *UpdatePanel) Content() fyne.CanvasObject {
	return page("Updates", "One signed central repository for every VICTORIA release and platform",
		card("Version status", p.current, p.latest, p.availability),
		card("Update actions", p.check, p.download, p.install, p.rollback, p.cancel, p.progress, p.status),
		card("Release notes", p.notes),
		card("Release history", p.releaseHistory),
		card("Update history", p.history),
	)
}

func (p *UpdatePanel) Close() {
	if p.manager != nil {
		p.manager.Close()
	}
}

func (p *UpdatePanel) receive(snapshot update.Snapshot) {
	p.schedule(func() { p.apply(snapshot) })
}

func (p *UpdatePanel) schedule(update func()) {
	if p.app != nil && p.app.Driver() != nil {
		p.app.Driver().DoFromGoroutine(update, false)
		return
	}
	update()
}

func (p *UpdatePanel) apply(snapshot update.Snapshot) {
	p.current.SetText("Current version: " + snapshot.CurrentVersion)
	latest := "Not checked"
	if snapshot.LatestVersion != "" {
		latest = snapshot.LatestVersion
	} else if snapshot.Checked {
		latest = "No compatible release"
	}
	p.latest.SetText("Latest compatible version: " + latest)
	availability := "Not checked"
	if snapshot.Checked {
		if snapshot.UpdateAvailable {
			availability = "Update available: " + snapshot.LatestVersion
		} else if snapshot.LatestVersion != "" {
			availability = "No update available"
		} else {
			availability = "No compatible update available"
		}
	}
	p.availability.SetText(availability)
	status := snapshot.Status
	if status == "" {
		status = "Ready"
	}
	if snapshot.Error != "" {
		if strings.HasPrefix(status, "Installed ") || strings.HasPrefix(status, "Rolled back to ") {
			status += "\nWarning: " + snapshot.Error
		} else {
			status = "Error: " + snapshot.Error
		}
	}
	if snapshot.HistoryError != "" {
		status += "\nHistory warning: " + snapshot.HistoryError
	}
	if snapshot.TotalBytes > 0 {
		status += fmt.Sprintf("\n%d / %d bytes", snapshot.DownloadedBytes, snapshot.TotalBytes)
	}
	p.status.SetText(status)
	p.progress.SetValue(snapshot.Progress)
	notes := snapshot.ReleaseNotes
	if notes == "" {
		notes = "No release notes loaded. Use Check for updates."
	}
	p.notes.SetText(notes)
	p.releaseHistory.SetText(formatReleaseHistory(snapshot.Releases))
	p.history.SetText(formatUpdateHistory(snapshot.History))

	busy := snapshot.Busy
	if busy {
		p.check.Disable()
		p.download.Disable()
		p.install.Disable()
		p.rollback.Disable()
		p.cancel.Enable()
		return
	}
	p.cancel.Disable()
	p.check.Enable()
	if snapshot.UpdateAvailable && snapshot.RepositoryConfigured && snapshot.TrustConfigured {
		p.download.Enable()
	} else {
		p.download.Disable()
	}
	if (snapshot.UpdateAvailable || snapshot.StagedVersion != "") && snapshot.InstallerAvailable && snapshot.TrustConfigured {
		p.install.Enable()
	} else {
		p.install.Disable()
	}
	if snapshot.RollbackAvailable && snapshot.InstallerAvailable && snapshot.TrustConfigured {
		p.rollback.Enable()
	} else {
		p.rollback.Disable()
	}
}

func formatReleaseHistory(releases []update.ReleaseSummary) string {
	if len(releases) == 0 {
		return "No signed release history loaded."
	}
	lines := make([]string, 0, len(releases))
	for _, release := range releases {
		lines = append(lines, fmt.Sprintf("%s  [%s]  %s", release.Version, release.Kind, release.ReleaseDate))
	}
	return strings.Join(lines, "\n")
}

func formatUpdateHistory(entries []update.HistoryEntry) string {
	if len(entries) == 0 {
		return "No update history recorded."
	}
	var lines []string
	for index := len(entries) - 1; index >= 0 && index >= len(entries)-8; index-- {
		entry := entries[index]
		line := fmt.Sprintf("%s  %s → %s  [%s]", entry.StartedAt.Format("2006-01-02 15:04"), entry.FromVersion, entry.ToVersion, entry.Status)
		if entry.Error != "" {
			line += "\n" + entry.Error
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n\n")
}
