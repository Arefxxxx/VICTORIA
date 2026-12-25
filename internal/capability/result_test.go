package capability

import "testing"

func TestCapabilityStatesDoNotContainValues(t *testing.T) {
	permission := PermissionRequiredResult[string]("PACKAGE_USAGE_STATS", "Usage access is needed.")
	if permission.HasValue() || permission.Value != nil {
		t.Fatal("permission state must not contain a value")
	}
	want := "Usage access is needed. (permission required: PACKAGE_USAGE_STATS)"
	if got := permission.DisplayReason(); got != want {
		t.Fatalf("DisplayReason() = %q, want %q", got, want)
	}
	if UnsupportedResult[string]("not supported").HasValue() {
		t.Fatal("unsupported state must not contain a value")
	}
}

func TestSupportedResultRequiresPayloadAtCallSite(t *testing.T) {
	result := SupportedResult(42)
	if !result.IsSupported() || !result.HasValue() || *result.Value != 42 {
		t.Fatalf("unexpected supported result: %#v", result)
	}
}
