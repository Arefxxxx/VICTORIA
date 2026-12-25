// Package monitoring turns real counter snapshots into foreground-only
// session state.
package monitoring

import (
	"fmt"
	"time"

	"github.com/Arefxxxx/VICTORIA/internal/models"
)

// Aggregator calculates rates from cumulative byte counters. The first sample
// establishes a baseline and deliberately produces no speed reading.
type Aggregator struct {
	window int

	previousReceived int64
	previousSent     int64
	previousAt       time.Time
	hasPrevious      bool

	downloadWindow []float64
	uploadWindow   []float64
}

// NewAggregator creates an aggregator with a rolling window of samples.
func NewAggregator(window int) (*Aggregator, error) {
	if window < 1 {
		return nil, fmt.Errorf("aggregation window must be at least 1")
	}
	return &Aggregator{window: window}, nil
}

// Add consumes one snapshot. A backwards or equal clock is ignored without
// advancing the baseline, so the next valid sample includes the full delta.
func (a *Aggregator) Add(receivedBytes, sentBytes int64, now time.Time) (*models.SpeedSample, error) {
	if receivedBytes < 0 || sentBytes < 0 {
		return nil, fmt.Errorf("OS byte counters cannot be negative")
	}
	if !a.hasPrevious {
		a.previousReceived = receivedBytes
		a.previousSent = sentBytes
		a.previousAt = now
		a.hasPrevious = true
		return nil, nil
	}

	seconds := now.Sub(a.previousAt).Seconds()
	if seconds <= 0 {
		return nil, nil
	}

	previousReceived := a.previousReceived
	previousSent := a.previousSent
	a.previousReceived = receivedBytes
	a.previousSent = sentBytes
	a.previousAt = now

	reset := false
	deltaReceived := receivedBytes - previousReceived
	if deltaReceived < 0 {
		reset = true
		deltaReceived = receivedBytes
	}
	deltaSent := sentBytes - previousSent
	if deltaSent < 0 {
		reset = true
		deltaSent = sentBytes
	}
	if reset {
		a.downloadWindow = nil
		a.uploadWindow = nil
	}

	download := float64(deltaReceived) * 8 / 1e6 / seconds
	upload := float64(deltaSent) * 8 / 1e6 / seconds
	a.downloadWindow = pushLimited(a.downloadWindow, download, a.window)
	a.uploadWindow = pushLimited(a.uploadWindow, upload, a.window)

	return &models.SpeedSample{
		DownloadMbps:       average(a.downloadWindow),
		UploadMbps:         average(a.uploadWindow),
		DeltaReceivedBytes: deltaReceived,
		DeltaSentBytes:     deltaSent,
		At:                 now,
		CounterReset:       reset,
	}, nil
}

// Reset discards the baseline and rolling rates.
func (a *Aggregator) Reset() {
	a.previousReceived = 0
	a.previousSent = 0
	a.previousAt = time.Time{}
	a.hasPrevious = false
	a.downloadWindow = nil
	a.uploadWindow = nil
}

func pushLimited(values []float64, value float64, window int) []float64 {
	values = append(values, value)
	if len(values) > window {
		values = values[len(values)-window:]
	}
	return values
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var total float64
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}
