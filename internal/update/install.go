package update

import (
	"context"
	"fmt"
)

// Applier is the platform trust boundary for installation. The manager calls
// it only after checksum and signature verification. Implementations must
// complete synchronously and must not retain the staged path for later use.
type Applier interface {
	Install(context.Context, Package, string) (RollbackInfo, error)
	Rollback(context.Context, Package, string, RollbackInfo) error
}

// UnsupportedApplier makes the missing platform integration explicit. It is
// provided for hosts that want to configure the failure reason in the UI.
type UnsupportedApplier struct {
	Reason string
}

func (a UnsupportedApplier) Install(context.Context, Package, string) (RollbackInfo, error) {
	return RollbackInfo{}, fmt.Errorf("%s", a.reason())
}

func (a UnsupportedApplier) Rollback(context.Context, Package, string, RollbackInfo) error {
	return fmt.Errorf("%s", a.reason())
}

func (a UnsupportedApplier) reason() string {
	if a.Reason == "" {
		return "No validated platform installer is configured; the package was not installed."
	}
	return a.Reason
}
