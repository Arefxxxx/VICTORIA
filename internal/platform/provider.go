// Package platform defines the boundary between Go application logic and OS
// network integrations.
package platform

import (
	"context"

	"github.com/Arefxxxx/VICTORIA/internal/capability"
	"github.com/Arefxxxx/VICTORIA/internal/models"
)

// Provider supplies real OS facts. Implementations must honor context
// cancellation and must not start work after StopNativeMonitoring returns.
type Provider interface {
	ConnectionSummary(context.Context) capability.Result[models.ConnectionSummary]
	InterfaceCounters(context.Context) capability.Result[[]models.InterfaceCounters]
	AppUsage(context.Context) capability.Result[[]models.AppUsageInfo]
	OpenPermissionSettings(context.Context) capability.Result[bool]
	StartNativeMonitoring(context.Context) error
	StopNativeMonitoring(context.Context) error
}

// UnsupportedProvider is an explicit fallback for a platform integration that
// has not been validated. It never substitutes sample or fabricated counters.
type UnsupportedProvider struct {
	reason string
}

// NewUnsupportedProvider creates a provider that reports its limitation.
func NewUnsupportedProvider(reason string) *UnsupportedProvider {
	if reason == "" {
		reason = "OS network integration is not available in this build."
	}
	return &UnsupportedProvider{reason: reason}
}

func (p *UnsupportedProvider) ConnectionSummary(context.Context) capability.Result[models.ConnectionSummary] {
	return capability.UnsupportedResult[models.ConnectionSummary](p.reason)
}

func (p *UnsupportedProvider) InterfaceCounters(context.Context) capability.Result[[]models.InterfaceCounters] {
	return capability.UnsupportedResult[[]models.InterfaceCounters](p.reason)
}

func (p *UnsupportedProvider) AppUsage(context.Context) capability.Result[[]models.AppUsageInfo] {
	return capability.UnsupportedResult[[]models.AppUsageInfo]("Per-application usage is unavailable until the platform provider is implemented.")
}

func (p *UnsupportedProvider) OpenPermissionSettings(context.Context) capability.Result[bool] {
	return capability.UnsupportedResult[bool]("No permission settings flow is available in this build.")
}

func (p *UnsupportedProvider) StartNativeMonitoring(context.Context) error {
	return nil
}

func (p *UnsupportedProvider) StopNativeMonitoring(context.Context) error {
	return nil
}
