package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type testRepository struct {
	manifest     []byte
	packages     map[string][]byte
	packageCalls int
}

func (r *testRepository) ReadManifest(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return append([]byte(nil), r.manifest...), nil
}

func (r *testRepository) OpenPackage(ctx context.Context, pkg Package) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.packageCalls++
	data, ok := r.packages[pkg.Path]
	if !ok {
		return nil, io.ErrUnexpectedEOF
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

type testApplier struct {
	installCalls  int
	rollbackCalls int
}

func (a *testApplier) Install(ctx context.Context, pkg Package, path string) (RollbackInfo, error) {
	if err := ctx.Err(); err != nil {
		return RollbackInfo{}, err
	}
	if _, err := os.Stat(path); err != nil {
		return RollbackInfo{}, err
	}
	a.installCalls++
	return RollbackInfo{PreviousVersion: "1.0.0", CreatedAt: time.Now().UTC()}, nil
}

func (a *testApplier) Rollback(ctx context.Context, pkg Package, path string, info RollbackInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	a.rollbackCalls++
	return nil
}

func testRelease(version string, platform Platform) Release {
	return Release{
		Version: version, ReleaseDate: "2026-01-01T00:00:00Z", Kind: "release",
		SupportedPlatforms: []Platform{platform}, Changelog: "Test release notes",
		Compatibility: Compatibility{MinimumSupportedVersion: "1.0.0"},
		Packages: []Package{{
			Platform: platform, Architecture: "amd64", Kind: "zip", FileName: "victoria.zip",
			Path: "releases/v" + version + "/victoria.zip", Size: 1, SHA256: "0",
		}},
	}
}

func makeSignedRepository(t *testing.T, releases []Release, packages map[string][]byte, manifestAlgorithms ...string) (*testRepository, TrustConfig) {
	t.Helper()
	metadataPublic, metadataPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	packagePublic, packagePrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for releaseIndex := range releases {
		for packageIndex := range releases[releaseIndex].Packages {
			pkg := &releases[releaseIndex].Packages[packageIndex]
			data, ok := packages[pkg.Path]
			if !ok {
				t.Fatalf("missing test package %s", pkg.Path)
			}
			digest := sha256.Sum256(data)
			pkg.Size = int64(len(data))
			pkg.SHA256 = hex.EncodeToString(digest[:])
			pkg.Signature = Signature{
				KeyID: "package-test", Algorithm: AlgorithmEd25519SHA256,
				Value: base64.StdEncoding.EncodeToString(ed25519.Sign(packagePrivate, digest[:])),
			}
		}
	}
	payload, err := json.Marshal(Manifest{SchemaVersion: 1, Releases: releases})
	if err != nil {
		t.Fatal(err)
	}
	manifestAlgorithm := AlgorithmEd25519
	if len(manifestAlgorithms) > 0 {
		manifestAlgorithm = manifestAlgorithms[0]
	}
	signatureMessage := payload
	if manifestAlgorithm == AlgorithmEd25519SHA256 {
		digest := sha256.Sum256(payload)
		signatureMessage = digest[:]
	}
	envelope := struct {
		Payload   json.RawMessage `json:"payload"`
		Signature Signature       `json:"signature"`
	}{
		Payload: payload,
		Signature: Signature{
			KeyID: "metadata-test", Algorithm: manifestAlgorithm,
			Value: base64.StdEncoding.EncodeToString(ed25519.Sign(metadataPrivate, signatureMessage)),
		},
	}
	manifest, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	trust := TrustConfig{
		MetadataKeyID: "metadata-test", MetadataPublicKey: base64.StdEncoding.EncodeToString(metadataPublic),
		PackageKeyID: "package-test", PackagePublicKey: base64.StdEncoding.EncodeToString(packagePublic),
	}
	return &testRepository{manifest: manifest, packages: packages}, trust
}

func newTestManager(t *testing.T, repository Repository, trust TrustConfig, applier Applier) *Manager {
	t.Helper()
	config := DefaultConfig("1.0.0")
	config.Repository = repository
	config.Trust = trust
	config.Applier = applier
	config.Platform = PlatformWindows
	config.Architecture = "amd64"
	config.StagingRoot = filepath.Join(t.TempDir(), "staging")
	config.HistoryPath = ""
	manager, err := NewManager(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(manager.Close)
	return manager
}

func TestInvalidHistoryDoesNotBlockManagerStartup(t *testing.T) {
	directory := t.TempDir()
	historyPath := filepath.Join(directory, "history.json")
	if err := os.WriteFile(historyPath, []byte("not JSON"), 0600); err != nil {
		t.Fatal(err)
	}
	config := DefaultConfig("1.0.0")
	config.HistoryPath = historyPath
	config.StagingRoot = filepath.Join(directory, "staging")
	manager, err := NewManager(config)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	snapshot := manager.Snapshot()
	if snapshot.HistoryError == "" || manager.historyPath != "" {
		t.Fatalf("invalid history was not safely disabled: %#v", snapshot)
	}
	if _, err := os.Stat(historyPath); err != nil {
		t.Fatal("invalid history file was removed")
	}
}

func TestCheckDownloadAndInstall(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("verified package bytes")}
	repository, trust := makeSignedRepository(t, []Release{testRelease("1.1.0", PlatformWindows)}, packages)
	applier := &testApplier{}
	manager := newTestManager(t, repository, trust, applier)
	if err := manager.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if snapshot := manager.Snapshot(); !snapshot.UpdateAvailable || snapshot.LatestVersion != "1.1.0" {
		t.Fatalf("unexpected update snapshot: %#v", snapshot)
	}
	result, err := manager.Download(context.Background(), "1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(result.Path); err != nil {
		t.Fatal(err)
	}
	if err := manager.Install(context.Background(), "1.1.0"); err != nil {
		t.Fatal(err)
	}
	snapshot := manager.Snapshot()
	if snapshot.CurrentVersion != "1.1.0" || applier.installCalls != 1 || len(snapshot.History) != 2 {
		t.Fatalf("install did not record the expected state: %#v", snapshot)
	}
}

func TestManifestAcceptsSHA256SignatureAlgorithm(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("verified package bytes")}
	repository, trust := makeSignedRepository(t, []Release{testRelease("1.1.0", PlatformWindows)}, packages, AlgorithmEd25519SHA256)
	manager := newTestManager(t, repository, trust, &testApplier{})
	if err := manager.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadRejectsTampering(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("verified package bytes")}
	repository, trust := makeSignedRepository(t, []Release{testRelease("1.1.0", PlatformWindows)}, packages)
	tampered := append([]byte(nil), packages[path]...)
	tampered[0] ^= 0xff
	repository.packages[path] = tampered
	applier := &testApplier{}
	manager := newTestManager(t, repository, trust, applier)
	if _, err := manager.Download(context.Background(), "1.1.0"); err == nil {
		t.Fatal("tampered package was accepted")
	}
	if applier.installCalls != 0 {
		t.Fatal("tampered package reached the applier")
	}
}

func TestIncompatiblePlatformIsNotOffered(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("mac package")}
	repository, trust := makeSignedRepository(t, []Release{testRelease("1.1.0", PlatformMacOS)}, packages)
	manager := newTestManager(t, repository, trust, &testApplier{})
	if err := manager.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if snapshot := manager.Snapshot(); snapshot.UpdateAvailable || snapshot.LatestVersion != "" || !snapshot.Checked {
		t.Fatalf("incompatible release was offered or check state was lost: %#v", snapshot)
	}
}

func TestPackagePathsArePlatformConfined(t *testing.T) {
	windowsPath := "platforms/windows/releases/v1.0.0/victoria.zip"
	if !packageDirectoryAllowed(windowsPath, PlatformWindows) {
		t.Fatal("matching Windows package path was rejected")
	}
	if packageDirectoryAllowed(windowsPath, PlatformMacOS) {
		t.Fatal("Windows package path was accepted for macOS")
	}
	if packageDirectoryAllowed("platforms/windows/releases/", PlatformWindows) {
		t.Fatal("a directory without a package filename was accepted")
	}
	repository, err := NewHTTPRepository("https://updates.example.test/victoria", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.packageURL(Package{Platform: PlatformWindows, URL: "https://updates.example.test/victoria/" + windowsPath}); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.packageURL(Package{Platform: PlatformWindows, URL: "https://updates.example.test/victoria/" + windowsPath + "?download=1"}); err == nil {
		t.Fatal("package URL with a query was accepted")
	}
	if _, err := repository.packageURL(Package{Platform: PlatformWindows, URL: "https://user@updates.example.test/victoria/" + windowsPath}); err == nil {
		t.Fatal("package URL with credentials was accepted")
	}
}

func TestPatchBaseMustBeOlder(t *testing.T) {
	release := testRelease("1.1.0", PlatformWindows)
	release.Kind = "patch"
	release.BaseVersion = "1.1.0"
	if err := validateRelease(release); err == nil {
		t.Fatal("patch with a non-older base version was accepted")
	}
	release.BaseVersion = "1.0.0"
	release.Kind = ""
	if err := validateRelease(release); err == nil {
		t.Fatal("release without required kind was accepted")
	}
}

func TestPatchRequiresInstalledBase(t *testing.T) {
	manager := newTestManager(t, nil, TrustConfig{}, &testApplier{})
	release := testRelease("1.2.0", PlatformWindows)
	release.Kind = "patch"
	release.BaseVersion = "1.1.0"
	if manager.releaseMatchesCurrent(release) {
		t.Fatal("patch was offered for a different installed base")
	}
	release.BaseVersion = "1.0.0"
	if !manager.releaseMatchesCurrent(release) {
		t.Fatal("patch was rejected for its declared installed base")
	}
}

func TestDirectDownloadRejectsIncompatibleRelease(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("incompatible package")}
	release := testRelease("1.1.0", PlatformWindows)
	release.Compatibility.MinimumSupportedVersion = "1.2.0"
	repository, trust := makeSignedRepository(t, []Release{release}, packages)
	manager := newTestManager(t, repository, trust, &testApplier{})
	if _, err := manager.Download(context.Background(), "1.1.0"); err == nil {
		t.Fatal("incompatible release was downloaded")
	}
	if repository.packageCalls != 0 {
		t.Fatal("incompatible release reached the package transport")
	}
}

func TestInstallRejectsStagedTampering(t *testing.T) {
	path := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{path: []byte("verified package bytes")}
	repository, trust := makeSignedRepository(t, []Release{testRelease("1.1.0", PlatformWindows)}, packages)
	applier := &testApplier{}
	manager := newTestManager(t, repository, trust, applier)
	result, err := manager.Download(context.Background(), "1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	tampered := append([]byte(nil), packages[path]...)
	tampered[0] ^= 0xff
	if err := os.WriteFile(result.Path, tampered, 0600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Install(context.Background(), "1.1.0"); err == nil {
		t.Fatal("tampered staged package was installed")
	}
	if applier.installCalls != 0 {
		t.Fatal("tampered staged package reached the applier")
	}
}

func TestSignedRollbackMetadataUsesCurrentRelease(t *testing.T) {
	oldPath := "releases/v1.0.0/victoria.zip"
	newPath := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{oldPath: []byte("old package"), newPath: []byte("new package")}
	oldRelease := testRelease("1.0.0", PlatformWindows)
	newRelease := testRelease("1.1.0", PlatformWindows)
	newRelease.Rollback = &RollbackInfo{PreviousVersion: "1.0.0", CreatedAt: time.Now().UTC()}
	repository, trust := makeSignedRepository(t, []Release{oldRelease, newRelease}, packages)
	applier := &testApplier{}
	config := DefaultConfig("1.1.0")
	config.Repository = repository
	config.Trust = trust
	config.Applier = applier
	config.Platform = PlatformWindows
	config.Architecture = "amd64"
	config.StagingRoot = filepath.Join(t.TempDir(), "staging")
	config.HistoryPath = ""
	manager, err := NewManager(config)
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Close()
	if err := manager.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !manager.Snapshot().RollbackAvailable {
		t.Fatal("signed current-release rollback target was not offered")
	}
	if err := manager.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if manager.Snapshot().CurrentVersion != "1.0.0" || applier.rollbackCalls != 1 {
		t.Fatalf("signed rollback did not restore the previous version: %#v", manager.Snapshot())
	}
}

func TestRollbackUsesVerifiedHistory(t *testing.T) {
	oldPath := "releases/v1.0.0/victoria.zip"
	newPath := "releases/v1.1.0/victoria.zip"
	packages := map[string][]byte{oldPath: []byte("old package"), newPath: []byte("new package")}
	releases := []Release{testRelease("1.0.0", PlatformWindows), testRelease("1.1.0", PlatformWindows)}
	repository, trust := makeSignedRepository(t, releases, packages)
	applier := &testApplier{}
	manager := newTestManager(t, repository, trust, applier)
	if err := manager.CheckForUpdates(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Download(context.Background(), "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Install(context.Background(), "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Rollback(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if manager.Snapshot().CurrentVersion != "1.0.0" || applier.rollbackCalls != 1 {
		t.Fatalf("rollback did not restore the recorded version: %#v", manager.Snapshot())
	}
}
