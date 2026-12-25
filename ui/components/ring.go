// Package components contains Fyne widgets used by the VICTORIA dashboard.
package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	fynetheme "fyne.io/fyne/v2/theme"
)

var uploadColor = color.NRGBA{R: 77, G: 163, B: 255, A: 255}

// Ring renders either one circular speed gauge or a two-segment usage donut.
// It is a widget so Fyne owns layout and rendering on the application thread.
type Ring struct {
	widget.BaseWidget
	Donut            bool
	Title            string
	ValueText        string
	Unit             string
	Caption          string
	Progress         float32
	DownloadFraction float32
	UploadFraction   float32
}

// NewGauge creates an empty gauge; no numeric value is invented.
func NewGauge(title string) *Ring {
	ring := &Ring{Title: title, ValueText: "—", Unit: "Mb/s", Caption: "Awaiting OS counter samples"}
	ring.ExtendBaseWidget(ring)
	return ring
}

// NewDonut creates an empty download/upload usage donut.
func NewDonut() *Ring {
	ring := &Ring{Donut: true, Title: "Session usage", ValueText: "—", Unit: "this session", Caption: "No OS counter samples yet"}
	ring.ExtendBaseWidget(ring)
	return ring
}

// SetGauge updates only a real measured value and its display fraction.
func (r *Ring) SetGauge(valueText string, progress float32) {
	r.Donut = false
	r.ValueText = valueText
	r.Progress = clamp01(progress)
	r.Refresh()
}

// SetUsage updates a donut from accumulated byte counts.
func (r *Ring) SetUsage(download, upload float32, totalText string) {
	r.Donut = true
	r.DownloadFraction = clamp01(download)
	r.UploadFraction = clamp01(upload)
	r.ValueText = totalText
	if download+upload <= 0 {
		r.DownloadFraction = 0
		r.UploadFraction = 0
		r.Caption = "No OS counter samples yet"
	} else {
		r.Caption = "Download / upload"
	}
	r.Refresh()
}

// SetCaption updates the honest empty/error explanation below the chart.
func (r *Ring) SetCaption(caption string) {
	r.Caption = caption
	r.Refresh()
}

// CreateRenderer is called by Fyne, not by application code.
func (r *Ring) CreateRenderer() fyne.WidgetRenderer {
	r.ExtendBaseWidget(r)
	renderer := &ringRenderer{ring: r}
	renderer.track = canvas.NewArc(0, 360, 0.82, color.NRGBA{R: 80, G: 80, B: 80, A: 255})
	renderer.first = canvas.NewArc(0, 0, 0.82, color.NRGBA{R: 16, G: 201, B: 141, A: 255})
	renderer.second = canvas.NewArc(0, 0, 0.82, uploadColor)
	renderer.value = canvas.NewText(r.ValueText, color.White)
	renderer.value.Alignment = fyne.TextAlignCenter
	renderer.value.TextSize = 28
	renderer.value.TextStyle.Bold = true
	renderer.unit = canvas.NewText(r.Unit, color.White)
	renderer.unit.Alignment = fyne.TextAlignCenter
	renderer.unit.TextSize = 14
	renderer.title = canvas.NewText(r.Title, color.White)
	renderer.title.Alignment = fyne.TextAlignCenter
	renderer.title.TextSize = 16
	renderer.caption = canvas.NewText(r.Caption, color.White)
	renderer.caption.Alignment = fyne.TextAlignCenter
	renderer.caption.TextSize = 12
	renderer.Refresh()
	return renderer
}

type ringRenderer struct {
	ring           *Ring
	track, first, second *canvas.Arc
	value, unit, title, caption *canvas.Text
}

func (r *ringRenderer) Destroy() {}

func (r *ringRenderer) Layout(size fyne.Size) {
	diameter := size.Width
	if size.Height < diameter {
		diameter = size.Height
	}
	diameter -= 24
	if diameter < 40 {
		diameter = 40
	}
	center := fyne.NewPos(size.Width/2, size.Height/2)
	for _, arc := range []*canvas.Arc{r.track, r.first, r.second} {
		arc.Move(center)
		arc.Resize(fyne.NewSize(diameter, diameter))
	}
	r.title.Move(fyne.NewPos(0, 0))
	r.title.Resize(fyne.NewSize(size.Width, 24))
	r.value.Move(fyne.NewPos(0, center.Y-32))
	r.value.Resize(fyne.NewSize(size.Width, 42))
	r.unit.Move(fyne.NewPos(0, center.Y+12))
	r.unit.Resize(fyne.NewSize(size.Width, 24))
	r.caption.Move(fyne.NewPos(0, center.Y+42))
	r.caption.Resize(fyne.NewSize(size.Width, 24))
}

func (r *ringRenderer) MinSize() fyne.Size {
	return fyne.NewSize(220, 220)
}

func (r *ringRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.first, r.second, r.title, r.value, r.unit, r.caption}
}

func (r *ringRenderer) Refresh() {
	variant := fyne.ThemeVariant(0)
	if app := fyne.CurrentApp(); app != nil {
		variant = app.Settings().ThemeVariant()
	}
	currentTheme := fynetheme.Current()
	foreground := currentTheme.Color(fynetheme.ColorNameForeground, variant)
	r.track.FillColor = currentTheme.Color(fynetheme.ColorNameDisabled, variant)
	r.first.FillColor = currentTheme.Color(fynetheme.ColorNamePrimary, variant)
	r.second.FillColor = uploadColor
	r.value.Color = foreground
	r.unit.Color = foreground
	r.title.Color = foreground
	r.caption.Color = foreground
	r.value.Text = r.ring.ValueText
	r.unit.Text = r.ring.Unit
	r.title.Text = r.ring.Title
	r.caption.Text = r.ring.Caption

	if r.ring.Donut {
		total := r.ring.DownloadFraction + r.ring.UploadFraction
		if total <= 0 {
			r.first.StartAngle = 0
			r.first.EndAngle = 0
			r.second.StartAngle = 0
			r.second.EndAngle = 0
		} else {
			downloadAngle := r.ring.DownloadFraction / total * 360
			r.first.StartAngle = 0
			r.first.EndAngle = downloadAngle
			r.second.StartAngle = downloadAngle
			r.second.EndAngle = 360
		}
	} else {
		r.first.StartAngle = 0
		r.first.EndAngle = clamp01(r.ring.Progress) * 360
		r.second.StartAngle = 0
		r.second.EndAngle = 0
	}
	for _, object := range r.Objects() {
		object.Refresh()
	}
}

func clamp01(value float32) float32 {
	if value != value || value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
