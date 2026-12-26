package update

import "testing"

func TestStrictJSONRejectsUnknownAndTrailingValues(t *testing.T) {
	var value struct {
		Name string `json:"name"`
	}
	if err := decodeJSONStrict([]byte(`{"name":"victoria","unexpected":true}`), &value); err == nil {
		t.Fatal("unknown JSON field was accepted")
	}
	if err := decodeJSONStrict([]byte(`{"name":"one"} {"name":"two"}`), &value); err == nil {
		t.Fatal("trailing JSON value was accepted")
	}
}

func TestParseAndCompareVersions(t *testing.T) {
	version, err := ParseVersion("v1.20.3")
	if err != nil {
		t.Fatal(err)
	}
	if version.String() != "1.20.3" {
		t.Fatalf("unexpected normalized version %s", version.String())
	}
	newer, err := ParseVersion("1.20.10")
	if err != nil {
		t.Fatal(err)
	}
	if CompareVersions(newer, version) != 1 || CompareVersions(version, newer) != -1 {
		t.Fatal("numeric semantic version comparison failed")
	}
	for _, invalid := range []string{"1.0", "01.0.0", "1.0.0-beta", "1.0.0+build"} {
		if _, err := ParseVersion(invalid); err == nil {
			t.Errorf("expected %q to be rejected", invalid)
		}
	}
	if _, err := ParseManifestVersion("v1.0.0"); err == nil {
		t.Fatal("manifest versions must not use a v prefix")
	}
}
