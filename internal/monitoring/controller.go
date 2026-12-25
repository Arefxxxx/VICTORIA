package monitoring

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Arefxxxx/VICTORIA/internal/capability"
	"github.com/Arefxxxx/VICTORIA/internal/models"
	"github.com/Arefxxxx/VICTORIA/internal/platform"
	"github.com/Arefxxxx/VICTORIA/internal/speedtest"
)

// Snapshot is an immutable-by-convention view for the UI. Call Snapshot on the
// controller rather than sharing the mutable controller state with goroutines.
type Snapshot struct {
	Running  bool
	Loading  bool

	ConnectionResult capability.Result[models.ConnectionSummary]
	ConnectionLoaded bool
	CountersResult   capability.Result[[]models.InterfaceCounters]
	CountersLoaded   bool
	AppUsageResult   capability.Result[[]models.AppUsageInfo]
	AppUsageLoaded   bool

	DownloadMbps     float64
	UploadMbps       float64
	HasSpeedSample   bool
	SessionDownloadedBytes int64
	SessionUploadedBytes   int64
	HasSessionUsage        bool
	SessionUsageIsLowerBound bool
	CounterResetDetected     bool
	MonitoringError          string

	Quality       *models.QualityMetrics
	QualityLoaded bool
	QualityError  string
	QualityRunning bool

	LastSpeedTest   *models.SpeedTestResult
	SpeedTestRunning bool
	SpeedTestPhase   string
	LiveTestMbps     float64
	SpeedTestError   string
}

// Controller owns foreground sampling and explicit diagnostics. A generation
// is incremented on every stop so late provider callbacks cannot commit data
// into a new foreground session.
type Controller struct {
	provider     platform.Provider
	speedService *speedtest.Service
	interval     time.Duration
	aggregator   *Aggregator

	mu               sync.Mutex
	snapshot         Snapshot
	onChange         func(Snapshot)
	disposed         bool
	generation       uint64
	runCancel        context.CancelFunc
	refreshing       bool
	appUsageSerial   uint64
	speedOperation   uint64
	qualityOperation uint64
	speedCancel      context.CancelFunc
	qualityCancel    context.CancelFunc
	speedRunning     bool
	qualityRunning   bool
}

// NewController constructs a controller without starting any work.
func NewController(provider platform.Provider, interval time.Duration, service *speedtest.Service) (*Controller, error) {
	if provider == nil {
		provider = platform.NewUnsupportedProvider("No OS provider is configured.")
	}
	if interval <= 0 {
		interval = 2 * time.Second
	}
	aggregator, err := NewAggregator(4)
	if err != nil {
		return nil, err
	}
	if service == nil {
		service, err = speedtest.NewService(speedtest.DefaultConfig())
		if err != nil {
			return nil, err
		}
	}
	return &Controller{
		provider:     provider,
		speedService: service,
		interval:     interval,
		aggregator:   aggregator,
		snapshot: Snapshot{
			SpeedTestPhase: "ready",
		},
	}, nil
}

// NewDefaultController uses the standard two-second foreground sample interval.
func NewDefaultController(provider platform.Provider) (*Controller, error) {
	return NewController(provider, 2*time.Second, nil)
}

// SetOnChange registers a UI callback. The callback is invoked without the
// controller lock held; Fyne callers must schedule widget updates on its driver.
func (c *Controller) SetOnChange(callback func(Snapshot)) {
	c.mu.Lock()
	c.onChange = callback
	snapshot := c.snapshot.Clone()
	c.mu.Unlock()
	if callback != nil {
		callback(snapshot)
	}
}

// Snapshot returns a copy of the current UI state.
func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshot.Clone()
}

// Start begins foreground monitoring. It never starts a speed test or quality
// probe. Repeated calls while running are no-ops.
func (c *Controller) Start() {
	c.mu.Lock()
	if c.disposed || c.snapshot.Running {
		c.mu.Unlock()
		return
	}
	c.generation++
	generation := c.generation
	ctx, cancel := context.WithCancel(context.Background())
	c.runCancel = cancel
	c.aggregator.Reset()
	c.refreshing = false
	c.snapshot.Running = true
	c.snapshot.Loading = true
	c.snapshot.HasSpeedSample = false
	c.snapshot.DownloadMbps = 0
	c.snapshot.UploadMbps = 0
	c.snapshot.MonitoringError = ""
	c.snapshot.ConnectionLoaded = false
	c.snapshot.CountersLoaded = false
	c.mu.Unlock()

	go c.startNative(ctx, generation)
	go c.run(ctx, generation)
	c.notify()
}

func (c *Controller) startNative(ctx context.Context, generation uint64) {
	if err := c.provider.StartNativeMonitoring(ctx); err != nil {
		c.mu.Lock()
		if c.isCurrentLocked(generation) {
			c.snapshot.MonitoringError = fmt.Sprintf("Could not start native monitoring: %v", err)
		}
		c.mu.Unlock()
		c.notify()
	}
}

func (c *Controller) run(ctx context.Context, generation uint64) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	c.refresh(ctx, generation)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.refresh(ctx, generation)
		}
	}
}

// Stop cancels sampling and diagnostics, invalidates late callbacks, and asks
// the native provider to release its monitor. Session totals remain available
// as a record of the previous foreground session.
func (c *Controller) Stop() {
	c.stop(false)
}

// Dispose permanently stops the controller.
func (c *Controller) Dispose() {
	c.stop(true)
}

func (c *Controller) stop(dispose bool) {
	c.mu.Lock()
	if c.disposed {
		c.mu.Unlock()
		return
	}
	if dispose {
		c.disposed = true
	}
	wasRunning := c.snapshot.Running
	wasSpeedTest := c.speedRunning
	wasQuality := c.qualityRunning
	c.generation++
	c.snapshot.Running = false
	c.snapshot.Loading = false
	c.snapshot.HasSpeedSample = false
	c.snapshot.DownloadMbps = 0
	c.snapshot.UploadMbps = 0
	c.snapshot.ConnectionLoaded = false
	c.snapshot.CountersLoaded = false
	c.snapshot.AppUsageLoaded = false
	c.snapshot.AppUsageResult = capability.Result[[]models.AppUsageInfo]{}
	c.snapshot.QualityRunning = false
	c.snapshot.SpeedTestRunning = false
	c.refreshing = false
	runCancel := c.runCancel
	speedCancel := c.speedCancel
	qualityCancel := c.qualityCancel
	c.runCancel = nil
	c.speedCancel = nil
	c.qualityCancel = nil
	c.speedRunning = false
	c.qualityRunning = false
	if wasSpeedTest {
		c.snapshot.SpeedTestPhase = "cancelled"
	}
	if wasQuality {
		c.snapshot.Quality = nil
		c.snapshot.QualityError = "Measurement cancelled because the app left the foreground."
	}
	c.mu.Unlock()

	if runCancel != nil {
		runCancel()
	}
	if speedCancel != nil {
		speedCancel()
	}
	if qualityCancel != nil {
		qualityCancel()
	}
	if wasRunning || dispose {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		err := c.provider.StopNativeMonitoring(ctx)
		cancel()
		if err != nil {
			c.mu.Lock()
			c.snapshot.MonitoringError = fmt.Sprintf("Could not stop native monitoring cleanly: %v", err)
			c.mu.Unlock()
		}
	}
	c.notify()
}

// Refresh performs one foreground counter/connection read. Concurrent reads
// are coalesced; a stopped controller ignores the request.
func (c *Controller) Refresh(ctx context.Context) {
	c.mu.Lock()
	generation := c.generation
	c.mu.Unlock()
	c.refresh(ctx, generation)
}

func (c *Controller) refresh(ctx context.Context, generation uint64) {
	c.mu.Lock()
	if !c.isCurrentLocked(generation) || c.refreshing {
		c.mu.Unlock()
		return
	}
	c.refreshing = true
	c.mu.Unlock()

	defer c.finishRefresh(generation)
	counters := c.provider.InterfaceCounters(ctx)
	if ctx.Err() != nil {
		return
	}
	connection := c.provider.ConnectionSummary(ctx)
	if ctx.Err() != nil {
		return
	}
	c.commitRefresh(generation, counters, connection)
}

func (c *Controller) finishRefresh(generation uint64) {
	c.mu.Lock()
	notify := false
	if generation == c.generation {
		c.refreshing = false
		notify = true
	}
	c.mu.Unlock()
	if notify {
		c.notify()
	}
}

func (c *Controller) commitRefresh(generation uint64, counters capability.Result[[]models.InterfaceCounters], connection capability.Result[models.ConnectionSummary]) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.isCurrentLocked(generation) {
		return
	}
	c.snapshot.CountersResult = counters
	c.snapshot.CountersLoaded = true
	c.snapshot.ConnectionResult = connection
	c.snapshot.ConnectionLoaded = true
	c.snapshot.Loading = false
	c.snapshot.MonitoringError = ""

	if connection.IsSupported() && !connection.HasValue() {
		c.failRefreshLocked("Supported connection summary did not include a value.")
		return
	}
	if !counters.IsSupported() {
		c.aggregator.Reset()
		c.clearSpeedLocked()
		return
	}
	if !counters.HasValue() {
		c.failRefreshLocked("Supported interface counters did not include a value.")
		return
	}
	rows := *counters.Value
	if len(rows) == 0 {
		c.aggregator.Reset()
		c.clearSpeedLocked()
		return
	}

	var received, sent int64
	var capturedAt time.Time
	for index, row := range rows {
		if row.ReceivedBytes < 0 || row.SentBytes < 0 {
			c.failRefreshLocked("OS returned a negative byte counter.")
			return
		}
		if index == 0 {
			capturedAt = row.CapturedAt
		} else if !row.CapturedAt.Equal(capturedAt) {
			c.failRefreshLocked("Interface counters do not share one capture time; their summed rate would be ambiguous.")
			return
		}
		received += row.ReceivedBytes
		sent += row.SentBytes
	}
	sample, err := c.aggregator.Add(received, sent, capturedAt)
	if err != nil {
		c.failRefreshLocked(err.Error())
		return
	}
	if sample == nil {
		c.clearSpeedLocked()
		return
	}
	c.snapshot.DownloadMbps = sample.DownloadMbps
	c.snapshot.UploadMbps = sample.UploadMbps
	c.snapshot.HasSpeedSample = true
	c.snapshot.HasSessionUsage = true
	c.snapshot.SessionDownloadedBytes += sample.DeltaReceivedBytes
	c.snapshot.SessionUploadedBytes += sample.DeltaSentBytes
	if sample.CounterReset {
		c.snapshot.CounterResetDetected = true
		c.snapshot.SessionUsageIsLowerBound = true
	}
}

func (c *Controller) failRefreshLocked(message string) {
	c.snapshot.MonitoringError = message
	c.snapshot.Loading = false
	c.clearSpeedLocked()
}

func (c *Controller) clearSpeedLocked() {
	c.snapshot.HasSpeedSample = false
	c.snapshot.DownloadMbps = 0
	c.snapshot.UploadMbps = 0
}

// RefreshAppUsage reads application usage only while foreground monitoring is
// active. It is not part of the periodic counter request.
func (c *Controller) RefreshAppUsage(ctx context.Context) {
	c.mu.Lock()
	if !c.snapshot.Running || c.disposed {
		c.mu.Unlock()
		return
	}
	generation := c.generation
	c.appUsageSerial++
	serial := c.appUsageSerial
	c.mu.Unlock()

	result := c.provider.AppUsage(ctx)
	c.mu.Lock()
	if c.isCurrentLocked(generation) && serial == c.appUsageSerial {
		c.snapshot.AppUsageResult = result
		c.snapshot.AppUsageLoaded = true
	}
	c.mu.Unlock()
	c.notify()
}

// OpenPermissionSettings is called only by an explicit settings button.
func (c *Controller) OpenPermissionSettings(ctx context.Context) capability.Result[bool] {
	return c.provider.OpenPermissionSettings(ctx)
}

// RunSpeedTest starts one explicitly requested diagnostic. The caller may
// cancel its context; CancelSpeedTest provides the UI-friendly cancellation path.
func (c *Controller) RunSpeedTest(ctx context.Context, onProgress speedtest.ProgressFunc) {
	c.mu.Lock()
	if !c.snapshot.Running || c.disposed || c.speedRunning || c.qualityRunning {
		c.mu.Unlock()
		return
	}
	generation := c.generation
	c.speedOperation++
	operation := c.speedOperation
	operationContext, cancel := context.WithCancel(ctx)
	c.speedCancel = cancel
	c.speedRunning = true
	c.snapshot.SpeedTestRunning = true
	c.snapshot.SpeedTestPhase = "connect"
	c.snapshot.LiveTestMbps = 0
	c.snapshot.SpeedTestError = ""
	c.mu.Unlock()
	c.notify()

	result, err := c.speedService.Run(operationContext, func(mbps float64, phase string) {
		c.mu.Lock()
		if !c.isCurrentLocked(generation) || operation != c.speedOperation {
			c.mu.Unlock()
			return
		}
		c.snapshot.LiveTestMbps = mbps
		c.snapshot.SpeedTestPhase = phase
		callback := c.onChange
		snapshot := c.snapshot.Clone()
		c.mu.Unlock()
		if callback != nil {
			callback(snapshot)
		}
	})
	cancel()

	c.mu.Lock()
	if c.isCurrentLocked(generation) && operation == c.speedOperation {
		c.speedRunning = false
		c.speedCancel = nil
		switch {
		case err == nil:
			c.snapshot.LastSpeedTest = &result
			c.snapshot.SpeedTestPhase = "done"
		case errors.Is(err, context.Canceled):
			c.snapshot.SpeedTestPhase = "cancelled"
		default:
			c.snapshot.SpeedTestPhase = "error"
			c.snapshot.SpeedTestError = friendlyError(err)
		}
	}
	c.mu.Unlock()
	c.notify()
}

// CancelSpeedTest requests cancellation of the active diagnostic.
func (c *Controller) CancelSpeedTest() {
	c.mu.Lock()
	if c.speedCancel != nil {
		c.speedCancel()
		c.snapshot.SpeedTestPhase = "cancelling"
	}
	c.mu.Unlock()
	c.notify()
}

// MeasureQuality performs an explicit TCP-connect quality measurement.
func (c *Controller) MeasureQuality(ctx context.Context) {
	c.mu.Lock()
	if !c.snapshot.Running || c.disposed || c.speedRunning || c.qualityRunning {
		c.mu.Unlock()
		return
	}
	generation := c.generation
	c.qualityOperation++
	operation := c.qualityOperation
	operationContext, cancel := context.WithCancel(ctx)
	c.qualityCancel = cancel
	c.qualityRunning = true
	c.snapshot.QualityRunning = true
	c.snapshot.QualityError = ""
	c.mu.Unlock()
	c.notify()

	result, err := c.speedService.ProbeQuality(operationContext)
	cancel()
	c.mu.Lock()
	if c.isCurrentLocked(generation) && operation == c.qualityOperation {
		c.qualityRunning = false
		c.qualityCancel = nil
		c.snapshot.QualityRunning = false
		if err != nil {
			if errors.Is(err, context.Canceled) {
				c.snapshot.Quality = nil
				c.snapshot.QualityError = "Measurement cancelled."
			} else {
				c.snapshot.QualityError = friendlyError(err)
			}
		} else {
			c.snapshot.Quality = &result
			c.snapshot.QualityLoaded = true
		}
	}
	c.mu.Unlock()
	c.notify()
}

// CancelQuality requests cancellation of the active quality measurement.
func (c *Controller) CancelQuality() {
	c.mu.Lock()
	if c.qualityCancel != nil {
		c.qualityCancel()
	}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) isCurrentLocked(generation uint64) bool {
	return !c.disposed && c.snapshot.Running && generation == c.generation
}

func (c *Controller) notify() {
	c.mu.Lock()
	callback := c.onChange
	snapshot := c.snapshot.Clone()
	c.mu.Unlock()
	if callback != nil {
		callback(snapshot)
	}
}

func friendlyError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "The speed test timed out. Check your connection and try again."
	}
	return err.Error()
}

// Clone prevents a caller from changing the controller's current snapshot.
func (s Snapshot) Clone() Snapshot {
	s.ConnectionResult = cloneResult(s.ConnectionResult)
	s.CountersResult = cloneResult(s.CountersResult)
	s.AppUsageResult = cloneResult(s.AppUsageResult)
	if s.Quality != nil {
		quality := *s.Quality
		s.Quality = &quality
	}
	if s.LastSpeedTest != nil {
		result := *s.LastSpeedTest
		s.LastSpeedTest = &result
	}
	return s
}

func cloneResult[T any](result capability.Result[T]) capability.Result[T] {
	if result.Value == nil {
		return result
	}
	value := *result.Value
	result.Value = &value
	return result
}
