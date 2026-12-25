package models

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.00 GB"},
	}
	for _, test := range tests {
		if got := FormatBytes(test.bytes); got != test.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", test.bytes, got, test.want)
		}
	}
}

func TestFormatMbps(t *testing.T) {
	if got := FormatMbps(9.876); got != "9.88" {
		t.Fatalf("FormatMbps(9.876) = %q", got)
	}
	if got := FormatMbps(12.34); got != "12.3" {
		t.Fatalf("FormatMbps(12.34) = %q", got)
	}
	if got := FormatMbps(123.4); got != "123" {
		t.Fatalf("FormatMbps(123.4) = %q", got)
	}
}

func TestAppUsageTotalAndEmptyQuality(t *testing.T) {
	usage := AppUsageInfo{DownloadedBytes: 10, UploadedBytes: 20}
	if got := usage.TotalBytes(); got != 30 {
		t.Fatalf("TotalBytes() = %d, want 30", got)
	}
	if !(QualityMetrics{}).IsEmpty() {
		t.Fatal("zero quality metrics must be empty")
	}
}
