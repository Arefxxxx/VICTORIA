// Package capability defines honest OS capability results.
package capability

import "fmt"

// Kind describes whether and how an OS value is available.
type Kind string

const (
	SupportedCapability    Kind = "supported"
	PermissionRequiredCapability Kind = "permission_required"
	RestrictedCapability   Kind = "restricted"
	UnsupportedCapability  Kind = "unsupported"
)

// Result is a typed capability result. Value is nil for every non-supported
// state, preventing callers from accidentally displaying a fabricated value.
type Result[T any] struct {
	Kind       Kind
	Value      *T
	Reason     string
	Permission string
}

// SupportedResult wraps a real provider value.
func SupportedResult[T any](value T) Result[T] {
	return Result[T]{Kind: SupportedCapability, Value: &value}
}

// PermissionRequiredResult requests a specific OS permission.
func PermissionRequiredResult[T any](permission, reason string) Result[T] {
	return Result[T]{Kind: PermissionRequiredCapability, Permission: permission, Reason: reason}
}

// RestrictedResult reports an OS or build restriction.
func RestrictedResult[T any](reason string) Result[T] {
	return Result[T]{Kind: RestrictedCapability, Reason: reason}
}

// UnsupportedResult reports a platform capability that is not available.
func UnsupportedResult[T any](reason string) Result[T] {
	return Result[T]{Kind: UnsupportedCapability, Reason: reason}
}

// IsSupported reports the capability state, not whether Value is non-nil.
// Callers must still validate a supported result's payload.
func (r Result[T]) IsSupported() bool {
	return r.Kind == SupportedCapability
}

// HasValue reports whether a supported payload is present.
func (r Result[T]) HasValue() bool {
	return r.IsSupported() && r.Value != nil
}

// DisplayReason returns a UI-ready explanation for unavailable states.
func (r Result[T]) DisplayReason() string {
	reason := r.Reason
	if reason == "" {
		switch r.Kind {
		case PermissionRequiredCapability:
			reason = "Permission required."
		case RestrictedCapability:
			reason = "Restricted by the operating system."
		case UnsupportedCapability:
			reason = "Not available on this platform."
		default:
			return ""
		}
	}
	if r.Kind == PermissionRequiredCapability && r.Permission != "" {
		return fmt.Sprintf("%s (permission required: %s)", reason, r.Permission)
	}
	return reason
}
