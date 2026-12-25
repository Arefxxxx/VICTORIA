// Package speedtest implements explicitly requested network diagnostics.
// Nothing in this package starts a test on its own.
package speedtest

import (
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Arefxxxx/VICTORIA/internal/models"
)

// ProgressFunc receives a measured rate and the current phase.
type ProgressFunc func(mbps float64, phase string)

// Config controls one explicitly requested diagnostic. HTTPClient and
// DialContext are test seams; production callers normally leave them nil.
type Config struct {
	Host          string
	Port          int
	BaseURL       string
	DownloadBytes int64
	UploadBytes   int64
	ProbeCount    int
	HTTPClient    *http.Client
	DialContext   func(context.Context, string, string) (net.Conn, error)
}

// DefaultConfig returns the same public measurement methodology as the
// existing application. No request is made by this function.
func DefaultConfig() Config {
	return Config{
		Host:          "speed.cloudflare.com",
		Port:          443,
		DownloadBytes: 25 * 1024 * 1024,
		UploadBytes:   10 * 1024 * 1024,
		ProbeCount:    10,
	}
}

// Service owns no background worker. Each Run or ProbeQuality call uses the
// caller's context and finishes when that context is cancelled.
type Service struct {
	config      Config
	client      *http.Client
	dialContext func(context.Context, string, string) (net.Conn, error)
}

// NewService validates a diagnostic configuration without making requests.
func NewService(config Config) (*Service, error) {
	if config.Host == "" && config.BaseURL == "" {
		return nil, fmt.Errorf("speed test host must not be empty")
	}
	if config.Port < 1 || config.Port > 65535 {
		return nil, fmt.Errorf("speed test port must be between 1 and 65535")
	}
	if config.DownloadBytes <= 0 || config.UploadBytes <= 0 || config.ProbeCount <= 0 {
		return nil, fmt.Errorf("speed test sizes and probe count must be positive")
	}
	if config.BaseURL != "" {
		parsed, err := url.Parse(config.BaseURL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return nil, fmt.Errorf("speed test base URL is invalid")
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return nil, fmt.Errorf("speed test base URL must use HTTP or HTTPS")
		}
	}

	client := config.HTTPClient
	if client == nil {
		client = &http.Client{}
	}
	// A speed test is one explicit operation, not a redirect crawler.
	clientCopy := *client
	clientCopy.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}

	dialContext := config.DialContext
	if dialContext == nil {
		dialer := &net.Dialer{Timeout: 5 * time.Second}
		dialContext = dialer.DialContext
	}
	return &Service{config: config, client: &clientCopy, dialContext: dialContext}, nil
}

// ProbeQuality performs only the requested TCP-connect probes. PingMs is
// connect latency, not ICMP ping; loss is failed probes divided by attempts.
func (s *Service) ProbeQuality(ctx context.Context) (models.QualityMetrics, error) {
	if err := ctx.Err(); err != nil {
		return models.QualityMetrics{}, err
	}
	samples := make([]float64, 0, s.config.ProbeCount)
	failures := 0
	for i := 0; i < s.config.ProbeCount; i++ {
		if err := ctx.Err(); err != nil {
			return models.QualityMetrics{}, err
		}
		milliseconds, err := s.probeOnce(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return models.QualityMetrics{}, ctx.Err()
			}
			failures++
			continue
		}
		samples = append(samples, milliseconds)
	}

	loss := float64(failures) / float64(s.config.ProbeCount) * 100
	result := models.QualityMetrics{PacketLossPercent: &loss}
	if len(samples) == 0 {
		return result, nil
	}

	var mean float64
	for _, sample := range samples {
		mean += sample
	}
	mean /= float64(len(samples))
	var variance float64
	for _, sample := range samples {
		difference := sample - mean
		variance += difference * difference
	}
	variance /= float64(len(samples))
	jitter := math.Sqrt(variance)
	result.PingMs = &mean
	result.JitterMs = &jitter
	return result, nil
}

// Run performs quality probes, then a download and upload. It is called only
// by an explicit user action in the application controller.
func (s *Service) Run(ctx context.Context, onProgress ProgressFunc) (models.SpeedTestResult, error) {
	if err := ctx.Err(); err != nil {
		return models.SpeedTestResult{}, err
	}
	defer s.client.CloseIdleConnections()

	quality, err := s.ProbeQuality(ctx)
	if err != nil {
		return models.SpeedTestResult{}, err
	}
	if quality.PingMs == nil {
		return models.SpeedTestResult{}, fmt.Errorf("could not establish a TCP connection; check your network")
	}

	downloadMbps, err := s.download(ctx, onProgress)
	if err != nil {
		return models.SpeedTestResult{}, err
	}
	uploadMbps, err := s.upload(ctx, onProgress)
	if err != nil {
		return models.SpeedTestResult{}, err
	}
	return models.SpeedTestResult{
		DownloadMbps: downloadMbps,
		UploadMbps:   uploadMbps,
		PingMs:       *quality.PingMs,
		CompletedAt:  time.Now(),
	}, nil
}

func (s *Service) probeOnce(ctx context.Context) (float64, error) {
	dialContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	started := time.Now()
	connection, err := s.dialContext(dialContext, "tcp", s.address())
	if err != nil {
		return 0, err
	}
	_ = connection.Close()
	return float64(time.Since(started)) / float64(time.Millisecond), nil
}

func (s *Service) address() string {
	return net.JoinHostPort(s.config.Host, strconv.Itoa(s.config.Port))
}

func (s *Service) endpoint(path string) string {
	if s.config.BaseURL != "" {
		return strings.TrimRight(s.config.BaseURL, "/") + path
	}
	return "https://" + s.address() + path
}

func (s *Service) download(ctx context.Context, onProgress ProgressFunc) (float64, error) {
	requestContext, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	path := "/__down?bytes=" + strconv.FormatInt(s.config.DownloadBytes, 10)
	request, err := http.NewRequestWithContext(requestContext, http.MethodGet, s.endpoint(path), nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("Accept-Encoding", "identity")
	response, err := s.client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("download request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return 0, fmt.Errorf("download endpoint returned %s", response.Status)
	}
	return readDownload(requestContext, response.Body, onProgress)
}

func readDownload(ctx context.Context, body io.Reader, onProgress ProgressFunc) (float64, error) {
	// Headers have already arrived. Only body transfer time is included.
	started := time.Now()
	buffer := make([]byte, 64*1024)
	var received int64
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		count, readErr := body.Read(buffer)
		if count > 0 {
			received += int64(count)
			if onProgress != nil {
				elapsed := time.Since(started).Seconds()
				if elapsed > 0 {
					onProgress(float64(received)*8/1e6/elapsed, "download")
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return 0, fmt.Errorf("download body failed: %w", readErr)
		}
	}
	elapsed := time.Since(started).Seconds()
	if received == 0 || elapsed <= 0 {
		return 0, fmt.Errorf("download endpoint returned no measurable data")
	}
	return float64(received) * 8 / 1e6 / elapsed, nil
}

type zeroReader struct{}

func (zeroReader) Read(buffer []byte) (int, error) {
	for index := range buffer {
		buffer[index] = 0
	}
	return len(buffer), nil
}

type progressReader struct {
	reader    io.Reader
	started   time.Time
	sent      int64
	onProgress ProgressFunc
}

func (r *progressReader) Read(buffer []byte) (int, error) {
	count, err := r.reader.Read(buffer)
	if count > 0 {
		r.sent += int64(count)
		if r.onProgress != nil {
			elapsed := time.Since(r.started).Seconds()
			if elapsed > 0 {
				r.onProgress(float64(r.sent)*8/1e6/elapsed, "upload")
			}
		}
	}
	return count, err
}

func (s *Service) upload(ctx context.Context, onProgress ProgressFunc) (float64, error) {
	timeout := time.Duration(s.config.UploadBytes/(1024*1024)+15) * time.Second
	requestContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	body := &progressReader{
		reader:     io.LimitReader(zeroReader{}, s.config.UploadBytes),
		started:    time.Now(),
		onProgress: onProgress,
	}
	request, err := http.NewRequestWithContext(requestContext, http.MethodPost, s.endpoint("/__up"), body)
	if err != nil {
		return 0, err
	}
	request.ContentLength = s.config.UploadBytes
	request.Header.Set("Content-Type", "application/octet-stream")
	response, err := s.client.Do(request)
	if err != nil {
		return 0, fmt.Errorf("upload request failed: %w", err)
	}
	defer response.Body.Close()
	elapsed := time.Since(body.started).Seconds()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return 0, fmt.Errorf("upload endpoint returned %s", response.Status)
	}
	if body.sent != s.config.UploadBytes {
		return 0, fmt.Errorf("upload endpoint closed before the full payload was sent")
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return 0, fmt.Errorf("upload response failed: %w", err)
	}
	if err := requestContext.Err(); err != nil {
		return 0, err
	}
	if body.sent == 0 || elapsed <= 0 {
		return 0, fmt.Errorf("upload measurement was empty")
	}
	return float64(body.sent) * 8 / 1e6 / elapsed, nil
}
