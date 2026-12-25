// Package models contains the platform-neutral VICTORIA data contract.
// Values are populated only by an OS provider or an explicit diagnostic.
package models

import (
	"fmt"
	"math"
	"time"
)

// ConnectionKind describes the OS-reported connection type.
type ConnectionKind string

const (
	ConnectionWiFi       ConnectionKind = "wifi"
	ConnectionMobileData ConnectionKind = "mobile-data"
	ConnectionEthernet   ConnectionKind = "ethernet"
	ConnectionOther      ConnectionKind = "other"
	ConnectionUnknown    ConnectionKind = "unknown"
)

// ConnectionSummary is an OS connection snapshot. An empty Name means that
// the OS did not disclose a name; it is not a synthetic network name.
type ConnectionSummary struct {
	Kind         ConnectionKind
	Status       string
	Name         string
	LinkRateMbps *float64
}

// InterfaceCounters is one cumulative OS counter snapshot.
type InterfaceCounters struct {
	Name          string
	ReceivedBytes int64
	SentBytes     int64
	CapturedAt    time.Time
}

// SpeedSample is the result of comparing two counter snapshots.
type SpeedSample struct {
	DownloadMbps     float64
	UploadMbps       float64
	DeltaReceivedBytes int64
	DeltaSentBytes     int64
	At                 time.Time
	CounterReset       bool
}

// AppUsageInfo contains only usage returned by the OS. IsActive is nil when
// the platform cannot distinguish active from inactive applications.
type AppUsageInfo struct {
	ID              string
	Name            string
	DownloadedBytes int64
	UploadedBytes   int64
	IsActive        *bool
}

// TotalBytes returns the sum of the two OS-reported counters.
func (a AppUsageInfo) TotalBytes() int64 {
	return a.DownloadedBytes + a.UploadedBytes
}

// QualityMetrics uses TCP-connect measurements, not ICMP ping. Nil fields
// mean that the corresponding measurement is unavailable.
type QualityMetrics struct {
	PingMs           *float64
	JitterMs         *float64
	PacketLossPercent *float64
}

// IsEmpty reports whether no quality measurement was returned.
func (q QualityMetrics) IsEmpty() bool {
	return q.PingMs == nil && q.JitterMs == nil && q.PacketLossPercent == nil
}

// SpeedTestResult is a completed, explicitly requested diagnostic.
type SpeedTestResult struct {
	DownloadMbps float64
	UploadMbps   float64
	PingMs       float64
	CompletedAt  time.Time
}

// FormatBytes formats a byte count using binary units, matching the legacy UI.
func FormatBytes(bytes int64) string {
	const gb = int64(1024 * 1024 * 1024)
	const mb = int64(1024 * 1024)
	const kb = int64(1024)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

// FormatMbps formats a rate without hiding unavailable values.
func FormatMbps(mbps float64) string {
	if math.IsNaN(mbps) || math.IsInf(mbps, 0) || mbps < 0 {
		return "—"
	}
	switch {
	case mbps >= 100:
		return fmt.Sprintf("%.0f", mbps)
	case mbps >= 10:
		return fmt.Sprintf("%.1f", mbps)
	default:
		return fmt.Sprintf("%.2f", mbps)
	}
}
