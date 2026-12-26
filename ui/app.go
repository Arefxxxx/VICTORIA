// Package ui builds the Fyne application and connects it to the Go controller.
package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	victoria "github.com/Arefxxxx/VICTORIA"
	"github.com/Arefxxxx/VICTORIA/internal/capability"
	"github.com/Arefxxxx/VICTORIA/internal/models"
	"github.com/Arefxxxx/VICTORIA/internal/monitoring"
	"github.com/Arefxxxx/VICTORIA/internal/platform"
	"github.com/Arefxxxx/VICTORIA/internal/update"
	"github.com/Arefxxxx/VICTORIA/ui/components"
	vtheme "github.com/Arefxxxx/VICTORIA/ui/theme"
)

// UI owns Fyne widgets. Controller callbacks are scheduled on the Fyne driver
// before any widget is changed.
type UI struct {
	app        fyne.App
	controller  *monitoring.Controller
	window      fyne.Window
	updatePanel *UpdatePanel

	homeConnection *widget.Label
	homeCounters   *widget.Label
	homeDownload   *components.Ring
	homeUpload     *components.Ring
	homeDonut      *components.Ring
	homeDownloaded *widget.Label
	homeUploaded   *widget.Label
	homeTotal      *widget.Label
	refreshButton  *widget.Button

	applicationsUsage *widget.Label
	applicationsPermission *widget.Button
	applicationsPermissionResult *widget.Label

	usageDonut *components.Ring
	usageDownloaded *widget.Label
	usageUploaded *widget.Label
	usageTotal *widget.Label
	usageApplications *widget.Label

	networkConnection *widget.Label
	networkQuality *widget.Label
	networkMeasure *widget.Button

	speedGauge *components.Ring
	speedResult *widget.Label
	speedError *widget.Label
	speedStart *widget.Button
	speedCancel *widget.Button

	settingsTheme *widget.Select
	settingsMonitor *widget.Label
	settingsPermission *widget.Label
}

// New constructs the UI without starting monitoring or a diagnostic.
func New(application fyne.App, provider platform.Provider) (*UI, error) {
	controller, err := monitoring.NewDefaultController(provider)
	if err != nil {
		return nil, err
	}
	u := &UI{app: application, controller: controller}
	palette := vtheme.LoadTheme(application)
	application.Settings().SetTheme(vtheme.NewPaletteTheme(palette))
	u.initializeWidgets(palette)
	updateManager, err := update.NewManager(update.DefaultConfig(victoria.Version()))
	if err != nil {
		return nil, fmt.Errorf("initialize update manager: %w", err)
	}
	u.updatePanel = NewUpdatePanel(application, updateManager)
	u.window = application.NewWindow("VICTORIA")
	u.window.SetContent(u.makeTabs())
	if application.Driver() != nil && application.Driver().Device() != nil && !application.Driver().Device().IsMobile() {
		u.window.Resize(fyne.NewSize(1100, 760))
	}
	u.controller.SetOnChange(u.receive)
	u.apply(controller.Snapshot())
	return u, nil
}

// Run installs foreground lifecycle hooks and enters the Fyne event loop.
func (u *UI) Run() {
	u.window.Show()
	u.app.Lifecycle().SetOnStarted(func() { u.controller.Start() })
	u.app.Lifecycle().SetOnEnteredForeground(func() { u.controller.Start() })
	u.app.Lifecycle().SetOnExitedForeground(func() { u.controller.Stop() })
	u.app.Lifecycle().SetOnStopped(func() { u.controller.Dispose() })
	// Desktop drivers do not all emit the mobile foreground hooks. Start is
	// idempotent, so this also covers the initial desktop foreground.
	u.controller.Start()
	u.app.Run()
	u.controller.Dispose()
	if u.updatePanel != nil {
		u.updatePanel.Close()
	}
}

// Controller exposes the controller to integration tests without exposing UI
// widget internals.
func (u *UI) Controller() *monitoring.Controller {
	return u.controller
}

func (u *UI) initializeWidgets(palette vtheme.Palette) {
	u.homeConnection = newLabel("Waiting for OS network data…")
	u.homeCounters = newLabel("")
	u.homeDownload = components.NewGauge("Download")
	u.homeUpload = components.NewGauge("Upload")
	u.homeDonut = components.NewDonut()
	u.homeDownloaded = newLabel("")
	u.homeUploaded = newLabel("")
	u.homeTotal = newLabel("")
	u.refreshButton = widget.NewButton("Refresh now", func() { go u.refresh() })

	u.applicationsUsage = newLabel("Application usage is read only in the foreground.")
	u.applicationsPermission = widget.NewButton("Open permission settings", u.openPermissionSettings)
	u.applicationsPermissionResult = newLabel("")

	u.usageDonut = components.NewDonut()
	u.usageDownloaded = newLabel("")
	u.usageUploaded = newLabel("")
	u.usageTotal = newLabel("")
	u.usageApplications = newLabel("Application usage is read only in the foreground.")

	u.networkConnection = newLabel("Waiting for OS network data…")
	u.networkQuality = newLabel("Not measured. Probes run only when you tap Measure now.")
	u.networkMeasure = widget.NewButton("Measure now", func() { go u.controller.MeasureQuality(context.Background()) })

	u.speedGauge = components.NewGauge("Download")
	u.speedResult = newLabel("No speed test yet. Start one only when you tap.")
	u.speedError = newLabel("")
	u.speedStart = widget.NewButton("Start Test", func() { go u.controller.RunSpeedTest(context.Background(), nil) })
	u.speedCancel = widget.NewButton("Cancel", func() {
		u.controller.CancelSpeedTest()
		u.controller.CancelQuality()
	})

	palettes := vtheme.Palettes()
	options := make([]string, 0, len(palettes))
	for _, item := range palettes {
		options = append(options, item.Label)
	}
	u.settingsTheme = widget.NewSelect(options, u.changeTheme)
	u.settingsMonitor = newLabel("Monitoring stopped")
	u.settingsPermission = newLabel("Permission status is read only in the foreground.")
	// Set the initial value without invoking OnChanged or writing preferences.
	u.settingsTheme.Selected = palette.Label
}

func (u *UI) makeTabs() *container.AppTabs {
	location := container.TabLocationLeading
	if u.app.Driver() != nil && u.app.Driver().Device() != nil && u.app.Driver().Device().IsMobile() {
		location = container.TabLocationBottom
	}
	tabs := container.NewAppTabs(
		container.NewTabItem("Home", u.homePage()),
		container.NewTabItem("Applications", u.applicationsPage()),
		container.NewTabItem("Usage", u.usagePage()),
		container.NewTabItem("Network", u.networkPage()),
		container.NewTabItem("Speed Test", u.speedPage()),
		container.NewTabItem("Updates", u.updatePanel.Content()),
		container.NewTabItem("Settings", u.settingsPage()),
	)
	tabs.SetTabLocation(location)
	return tabs
}

func (u *UI) homePage() fyne.CanvasObject {
	return page("Home", "Live session overview",
		card("Connection", u.homeConnection, u.homeCounters),
		card("Right now", container.NewGridWithColumns(2, u.homeDownload, u.homeUpload)),
		card("Session totals", u.homeDownloaded, u.homeUploaded, u.homeTotal, u.refreshButton),
		card("Usage", u.homeDonut),
	)
}

func (u *UI) applicationsPage() fyne.CanvasObject {
	return page("Applications", "Network use per app — where the OS allows it",
		card("Applications", u.applicationsUsage, u.applicationsPermission, u.applicationsPermissionResult),
	)
}

func (u *UI) usagePage() fyne.CanvasObject {
	return page("Usage", "Recorded on-device, only while VICTORIA is open",
		card("Session usage", u.usageDonut, u.usageDownloaded, u.usageUploaded, u.usageTotal),
		card("Applications", u.usageApplications),
	)
}

func (u *UI) networkPage() fyne.CanvasObject {
	return page("Network", "Connection quality — measured only on your tap",
		card("Connection", u.networkConnection),
		card("Quality probes", u.networkQuality, u.networkMeasure,
			newLabel("TCP connect latency, not ICMP ping. Nothing is probed automatically.")),
	)
}

func (u *UI) speedPage() fyne.CanvasObject {
	return page("Speed Test", "Runs only when you start it — never automatically",
		card("Manual diagnostic", u.speedGauge, u.speedResult, u.speedStart, u.speedCancel, u.speedError,
			newLabel("A test transfers real data and runs only after your tap.")),
	)
}

func (u *UI) settingsPage() fyne.CanvasObject {
	return page("Settings", "Appearance and this device",
		card("Theme", u.settingsTheme),
		card("Foreground monitoring", u.settingsMonitor),
		card("Permissions", u.settingsPermission),
		card("Privacy by design", newLabel("• No background monitoring after close or background transition\n• No automatic startup\n• No telemetry or analytics SDK\n• No automatic speed tests\n• Speed tests transfer data only when you start them")),
		card("About", newLabel("VICTORIA\nGo + Fyne application\nReal OS facts only; unavailable data is reported honestly.")),
	)
}

func (u *UI) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	u.controller.Refresh(ctx)
	u.controller.RefreshAppUsage(ctx)
}

func (u *UI) openPermissionSettings() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		result := u.controller.OpenPermissionSettings(ctx)
		u.schedule(func() {
			if result.HasValue() && *result.Value {
				u.applicationsPermissionResult.SetText("System settings opened. Refresh usage when you return.")
				go u.refresh()
			} else {
				u.applicationsPermissionResult.SetText(result.DisplayReason())
			}
		})
	}()
}

func (u *UI) changeTheme(label string) {
	for _, palette := range vtheme.Palettes() {
		if strings.EqualFold(palette.Label, label) {
			vtheme.Apply(u.app, palette)
			u.apply(u.controller.Snapshot())
			return
		}
	}
}

func (u *UI) receive(snapshot monitoring.Snapshot) {
	u.schedule(func() { u.apply(snapshot) })
}

func (u *UI) schedule(update func()) {
	if u.app != nil && u.app.Driver() != nil {
		u.app.Driver().DoFromGoroutine(update, false)
		return
	}
	update()
}

func (u *UI) apply(snapshot monitoring.Snapshot) {
	connection := formatConnection(snapshot.ConnectionResult, snapshot.ConnectionLoaded)
	u.homeConnection.SetText(connection)
	u.networkConnection.SetText(connection)
	u.homeCounters.SetText(formatCounters(snapshot.CountersResult, snapshot.CountersLoaded, snapshot.MonitoringError))

	downloadText := "—"
	uploadText := "—"
	if snapshot.HasSpeedSample {
		downloadText = models.FormatMbps(snapshot.DownloadMbps)
		uploadText = models.FormatMbps(snapshot.UploadMbps)
	}
	u.homeDownload.SetGauge(downloadText, float32(snapshot.DownloadMbps/200))
	u.homeUpload.SetGauge(uploadText, float32(snapshot.UploadMbps/200))
	caption := "Awaiting OS counter samples"
	if snapshot.HasSpeedSample {
		caption = "Rolling average of real OS counters"
	} else if snapshot.CountersLoaded && !snapshot.CountersResult.IsSupported() {
		caption = snapshot.CountersResult.DisplayReason()
	}
	if snapshot.MonitoringError != "" {
		caption = snapshot.MonitoringError
	}
	u.homeDownload.SetCaption(caption)
	u.homeUpload.SetCaption(caption)

	downloaded := models.FormatBytes(snapshot.SessionDownloadedBytes)
	uploaded := models.FormatBytes(snapshot.SessionUploadedBytes)
	totalBytes := snapshot.SessionDownloadedBytes + snapshot.SessionUploadedBytes
	total := models.FormatBytes(totalBytes)
	if !snapshot.HasSessionUsage {
		downloaded = "—"
		uploaded = "—"
		total = "No session usage recorded yet"
	} else if snapshot.SessionUsageIsLowerBound {
		total += " (lower bound after counter reset)"
	}
	u.homeDownloaded.SetText("Downloaded this session: " + downloaded)
	u.homeUploaded.SetText("Uploaded this session: " + uploaded)
	u.homeTotal.SetText(total)
	u.usageDownloaded.SetText("Downloaded this session: " + downloaded)
	u.usageUploaded.SetText("Uploaded this session: " + uploaded)
	u.usageTotal.SetText(total)
	updateDonut(u.homeDonut, snapshot, totalBytes)
	updateDonut(u.usageDonut, snapshot, totalBytes)

	applicationsText := formatApplications(snapshot.AppUsageResult, snapshot.AppUsageLoaded)
	u.applicationsUsage.SetText(applicationsText)
	u.usageApplications.SetText(applicationsText)
	u.settingsPermission.SetText(applicationsText)
	canOpenPermission := snapshot.Running && snapshot.AppUsageResult.Kind == capability.PermissionRequiredCapability
	if canOpenPermission {
		u.applicationsPermission.Enable()
	} else {
		u.applicationsPermission.Disable()
	}

	u.networkQuality.SetText(formatQuality(snapshot))
	u.speedResult.SetText(formatSpeedResult(snapshot))
	u.speedError.SetText(snapshot.SpeedTestError)
	updateSpeedGauge(u.speedGauge, snapshot)

	monitorText := "Monitoring stopped"
	if snapshot.Running {
		monitorText = "Foreground monitoring active"
	}
	if snapshot.MonitoringError != "" {
		monitorText += "\n" + snapshot.MonitoringError
	}
	u.settingsMonitor.SetText(monitorText)

	setDiagnosticButtons(u.refreshButton, u.networkMeasure, u.speedStart, u.speedCancel, snapshot)
}

func updateDonut(donut *components.Ring, snapshot monitoring.Snapshot, totalBytes int64) {
	if !snapshot.HasSessionUsage || totalBytes <= 0 {
		donut.SetUsage(0, 0, "—")
	} else {
		download := float32(float64(snapshot.SessionDownloadedBytes) / float64(totalBytes))
		upload := float32(float64(snapshot.SessionUploadedBytes) / float64(totalBytes))
		donut.SetUsage(download, upload, models.FormatBytes(totalBytes))
	}
	if snapshot.MonitoringError != "" {
		donut.SetCaption(snapshot.MonitoringError)
	} else if snapshot.CountersLoaded && !snapshot.CountersResult.IsSupported() {
		donut.SetCaption(snapshot.CountersResult.DisplayReason())
	}
}

func updateSpeedGauge(gauge *components.Ring, snapshot monitoring.Snapshot) {
	value := "—"
	progress := float32(0)
	caption := "No automatic test"
	if snapshot.SpeedTestRunning {
		caption = snapshot.SpeedTestPhase
		if snapshot.SpeedTestPhase == "download" || snapshot.SpeedTestPhase == "upload" {
			value = models.FormatMbps(snapshot.LiveTestMbps)
			progress = float32(snapshot.LiveTestMbps / 200)
		}
	} else if snapshot.LastSpeedTest != nil && snapshot.SpeedTestPhase == "done" {
		value = models.FormatMbps(snapshot.LastSpeedTest.DownloadMbps)
		progress = float32(snapshot.LastSpeedTest.DownloadMbps / 200)
		caption = "Last manual test"
	} else if snapshot.SpeedTestPhase == "cancelled" {
		caption = "Test cancelled"
	} else if snapshot.SpeedTestPhase == "error" {
		caption = "Test not measured"
	}
	gauge.SetGauge(value, progress)
	gauge.SetCaption(caption)
}

func setDiagnosticButtons(refresh, measure, start, cancel *widget.Button, snapshot monitoring.Snapshot) {
	if snapshot.Running {
		refresh.Enable()
	} else {
		refresh.Disable()
	}
	diagnostic := snapshot.SpeedTestRunning || snapshot.QualityRunning
	if snapshot.Running && !diagnostic {
		measure.Enable()
		start.Enable()
	} else {
		measure.Disable()
		start.Disable()
	}
	if diagnostic {
		cancel.Enable()
	} else {
		cancel.Disable()
	}
	if snapshot.SpeedTestRunning {
		start.SetText("Testing…")
	} else if snapshot.LastSpeedTest != nil {
		start.SetText("Run Again")
	} else {
		start.SetText("Start Test")
	}
	if snapshot.QualityRunning {
		measure.SetText("Measuring…")
	} else {
		measure.SetText("Measure now")
	}
}

func formatConnection(result capability.Result[models.ConnectionSummary], loaded bool) string {
	if !loaded {
		return "Waiting for OS network data…"
	}
	if result.HasValue() {
		connection := *result.Value
		status := connection.Status
		if status == "" {
			status = "status unknown"
		}
		kind := connection.Kind
		if kind == "" {
			kind = models.ConnectionUnknown
		}
		name := connection.Name
		if name == "" {
			name = "name not reported"
		}
		text := fmt.Sprintf("%s · %s · %s", status, kind, name)
		if connection.LinkRateMbps != nil {
			text += fmt.Sprintf(" · %s Mb/s link", models.FormatMbps(*connection.LinkRateMbps))
		}
		return text
	}
	if reason := result.DisplayReason(); reason != "" {
		return reason
	}
	return "No connection data from the OS."
}

func formatCounters(result capability.Result[[]models.InterfaceCounters], loaded bool, monitoringError string) string {
	if monitoringError != "" {
		return monitoringError
	}
	if !loaded {
		return "Waiting for OS counter data…"
	}
	if result.HasValue() {
		return fmt.Sprintf("Received %d real OS interface counter row(s).", len(*result.Value))
	}
	if reason := result.DisplayReason(); reason != "" {
		return reason
	}
	return "No OS counter data."
}

func formatApplications(result capability.Result[[]models.AppUsageInfo], loaded bool) string {
	if !loaded {
		return "Application usage is read only while VICTORIA is in the foreground."
	}
	if result.HasValue() {
		rows := *result.Value
		if len(rows) == 0 {
			return "No application traffic reported by the OS yet."
		}
		var lines []string
		for _, row := range rows {
			name := row.Name
			if name == "" {
				name = row.ID
			}
			line := fmt.Sprintf("%s  ↓ %s · ↑ %s", name, models.FormatBytes(row.DownloadedBytes), models.FormatBytes(row.UploadedBytes))
			if row.IsActive != nil && *row.IsActive {
				line += " · active"
			}
			lines = append(lines, line)
		}
		return strings.Join(lines, "\n")
	}
	if reason := result.DisplayReason(); reason != "" {
		return reason
	}
	return "Application usage is unavailable."
}

func formatQuality(snapshot monitoring.Snapshot) string {
	if snapshot.Quality != nil && !snapshot.Quality.IsEmpty() {
		quality := snapshot.Quality
		return fmt.Sprintf("TCP connect: %s ms · Jitter: %s ms · Loss: %s %%", formatPointer(quality.PingMs), formatPointer(quality.JitterMs), formatPointer(quality.PacketLossPercent))
	}
	if snapshot.QualityRunning {
		return "Measuring TCP connect latency…"
	}
	if snapshot.QualityError != "" {
		return snapshot.QualityError
	}
	return "Not measured. Probes run only when you tap Measure now."
}

func formatSpeedResult(snapshot monitoring.Snapshot) string {
	if snapshot.LastSpeedTest != nil && snapshot.SpeedTestPhase == "done" {
		result := snapshot.LastSpeedTest
		return fmt.Sprintf("Download %s Mb/s · Upload %s Mb/s · TCP connect %s ms", models.FormatMbps(result.DownloadMbps), models.FormatMbps(result.UploadMbps), formatPointer(&result.PingMs))
	}
	if snapshot.SpeedTestRunning {
		return "Manual test phase: " + snapshot.SpeedTestPhase
	}
	return "No completed speed test. Start one only when you tap."
}

func formatPointer(value *float64) string {
	if value == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f", *value)
}

func newLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func page(title, subtitle string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	children := []fyne.CanvasObject{
		widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		newLabel(subtitle),
	}
	children = append(children, objects...)
	return container.NewScroll(container.NewPadded(container.NewVBox(children...)))
}

func card(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	return widget.NewCard(title, "", container.NewVBox(objects...))
}
