package monitoring

import (
	"testing"
	"time"
)

func TestAggregatorRequiresTwoValidSamples(t *testing.T) {
	aggregator, err := NewAggregator(4)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Unix(1000, 0)
	sample, err := aggregator.Add(1_000_000, 500_000, start)
	if err != nil || sample != nil {
		t.Fatalf("first sample = %#v, %v; want nil baseline", sample, err)
	}
	sample, err = aggregator.Add(2_000_000, 1_000_000, start.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if sample == nil {
		t.Fatal("second sample must produce a rate")
	}
	if sample.DownloadMbps != 8 || sample.UploadMbps != 4 {
		t.Fatalf("rates = %v/%v, want 8/4", sample.DownloadMbps, sample.UploadMbps)
	}
	if sample.DeltaReceivedBytes != 1_000_000 || sample.DeltaSentBytes != 500_000 {
		t.Fatalf("unexpected deltas: %#v", sample)
	}
}

func TestAggregatorDoesNotAdvanceBackwardsClock(t *testing.T) {
	aggregator, _ := NewAggregator(4)
	start := time.Unix(1000, 0)
	_, _ = aggregator.Add(1_000_000, 1_000_000, start)
	sample, err := aggregator.Add(2_000_000, 2_000_000, start.Add(-time.Second))
	if err != nil || sample != nil {
		t.Fatalf("backwards sample = %#v, %v", sample, err)
	}
	sample, err = aggregator.Add(3_000_000, 3_000_000, start.Add(time.Second))
	if err != nil || sample == nil {
		t.Fatalf("next valid sample = %#v, %v", sample, err)
	}
	if sample.DeltaReceivedBytes != 2_000_000 {
		t.Fatalf("delta = %d, want complete 2,000,000 byte delta", sample.DeltaReceivedBytes)
	}
}

func TestAggregatorMarksCounterReset(t *testing.T) {
	aggregator, _ := NewAggregator(4)
	start := time.Unix(1000, 0)
	_, _ = aggregator.Add(1_000_000, 1_000_000, start)
	sample, err := aggregator.Add(100, 200, start.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if sample == nil || !sample.CounterReset {
		t.Fatal("counter decrease must be marked as a reset")
	}
	if sample.DeltaReceivedBytes != 100 || sample.DeltaSentBytes != 200 {
		t.Fatalf("reset deltas = %#v", sample)
	}
}

func TestAggregatorRejectsInvalidInput(t *testing.T) {
	if _, err := NewAggregator(0); err == nil {
		t.Fatal("zero window must be rejected")
	}
	aggregator, _ := NewAggregator(1)
	if _, err := aggregator.Add(-1, 0, time.Now()); err == nil {
		t.Fatal("negative counter must be rejected")
	}
}
