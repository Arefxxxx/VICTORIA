package speedtest

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"io"
	"strings"
	"testing"
)

func successfulPipeDial(context.Context, string, string) (net.Conn, error) {
	client, server := net.Pipe()
	_ = server.Close()
	return client, nil
}

func TestNewServiceDoesNotMakeRequests(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		requests++
	}))
	defer server.Close()
	config := DefaultConfig()
	config.BaseURL = server.URL
	config.HTTPClient = server.Client()
	if _, err := NewService(config); err != nil {
		t.Fatal(err)
	}
	if requests != 0 {
		t.Fatalf("constructor made %d requests", requests)
	}
}

func TestProbeQualityUsesConnectSamples(t *testing.T) {
	config := DefaultConfig()
	config.ProbeCount = 3
	config.DialContext = successfulPipeDial
	service, err := NewService(config)
	if err != nil {
		t.Fatal(err)
	}
	quality, err := service.ProbeQuality(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if quality.PingMs == nil || quality.JitterMs == nil || quality.PacketLossPercent == nil {
		t.Fatalf("incomplete quality result: %#v", quality)
	}
	if *quality.PacketLossPercent != 0 {
		t.Fatalf("loss = %v, want 0", *quality.PacketLossPercent)
	}
}

func TestRunUsesExplicitHTTPMeasurement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/__down":
			_, _ = writer.Write(make([]byte, 1024))
		case "/__up":
			_, _ = request.Body.Read(make([]byte, 1024))
			writer.WriteHeader(http.StatusOK)
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	config := DefaultConfig()
	config.BaseURL = server.URL
	config.DownloadBytes = 1024
	config.UploadBytes = 1024
	config.ProbeCount = 1
	config.HTTPClient = server.Client()
	config.DialContext = successfulPipeDial
	service, err := NewService(config)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Run(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.DownloadMbps <= 0 || result.UploadMbps <= 0 || result.PingMs < 0 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestReadDownloadHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := readDownload(ctx, strings.NewReader("data"), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context canceled", err)
	}
}
