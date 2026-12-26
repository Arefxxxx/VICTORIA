package update

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func stagedKey(release Release, pkg Package) string {
	return release.Version + "|" + string(pkg.Platform) + "|" + pkg.Architecture + "|" + pkg.FileName
}

func (m *Manager) preparePackage(ctx context.Context, identifier uint64, version string, requireCompatible bool) (Release, Package, stagedPackage, error) {
	var release Release
	var pkg Package
	staged, found := m.getStaged(version)
	var err error
	if !found {
		release, pkg, err = m.selectPackageForVersion(ctx, version)
		if err != nil {
			return Release{}, Package{}, stagedPackage{}, err
		}
	} else {
		release, pkg = staged.release, staged.pkg
	}
	if requireCompatible {
		if !m.releaseMatchesCurrent(release) {
			return Release{}, Package{}, stagedPackage{}, fmt.Errorf("release %s is not compatible with the installed version, patch base, or platform", release.Version)
		}
		target, parseErr := ParseVersion(release.Version)
		if parseErr != nil {
			return Release{}, Package{}, stagedPackage{}, parseErr
		}
		m.mu.Lock()
		current := m.currentVersion
		m.mu.Unlock()
		if CompareVersions(target, current) <= 0 {
			return Release{}, Package{}, stagedPackage{}, fmt.Errorf("release %s is not newer than the installed version; use rollback for an older version", release.Version)
		}
	}
	if found {
		if err := m.verifyStagedPackage(staged); err != nil {
			m.mu.Lock()
			delete(m.staged, staged.key)
			m.mu.Unlock()
			_ = os.RemoveAll(staged.dir)
			return Release{}, Package{}, stagedPackage{}, fmt.Errorf("staged package verification failed: %w", err)
		}
		return release, pkg, staged, nil
	}
	staged, err = m.stagePackage(ctx, identifier, release, pkg)
	if err != nil {
		return Release{}, Package{}, stagedPackage{}, err
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		_ = os.RemoveAll(staged.dir)
		return Release{}, Package{}, stagedPackage{}, fmt.Errorf("update manager is closed")
	}
	m.staged[staged.key] = staged
	m.mu.Unlock()
	return staged.release, staged.pkg, staged, nil
}

func (m *Manager) getStaged(version string) (stagedPackage, bool) {
	target, err := ParseVersion(version)
	if err != nil {
		return stagedPackage{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, staged := range m.staged {
		candidate, err := ParseVersion(staged.release.Version)
		if err != nil || CompareVersions(candidate, target) != 0 {
			continue
		}
		if _, err := os.Stat(staged.path); err == nil {
			staged.release = cloneRelease(staged.release)
			return staged, true
		}
		delete(m.staged, staged.key)
		_ = os.RemoveAll(staged.dir)
	}
	return stagedPackage{}, false
}

// verifyStagedPackage re-reads a staged artifact instead of trusting its
// earlier download state. This protects Install and Rollback from later file
// modification, replacement, truncation, or symlink substitution.
func (m *Manager) verifyStagedPackage(staged stagedPackage) error {
	if staged.pkg.Size <= 0 {
		return fmt.Errorf("staged package has an invalid registered size")
	}
	info, err := os.Lstat(staged.path)
	if err != nil {
		return fmt.Errorf("could not inspect staged package: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("staged package is not a regular file")
	}
	if info.Size() != staged.pkg.Size {
		return fmt.Errorf("staged package size changed after download")
	}
	file, err := os.Open(staged.path)
	if err != nil {
		return fmt.Errorf("could not open staged package: %w", err)
	}
	defer file.Close()
	hasher := sha256.New()
	written, err := io.Copy(hasher, io.LimitReader(file, staged.pkg.Size))
	if err != nil {
		return fmt.Errorf("could not re-read staged package: %w", err)
	}
	if written != staged.pkg.Size {
		return fmt.Errorf("staged package was truncated")
	}
	var extra [1]byte
	n, readErr := io.ReadFull(file, extra[:])
	if n > 0 {
		return fmt.Errorf("staged package grew after download")
	}
	if readErr != io.EOF {
		return fmt.Errorf("could not check staged package length: %w", readErr)
	}
	digest := hasher.Sum(nil)
	if err := verifySHA256(staged.pkg.SHA256, digest); err != nil {
		return err
	}
	if err := verifySignature(m.trust.packageKey, m.trust.packageKeyID, staged.pkg.Signature, digest, AlgorithmEd25519SHA256); err != nil {
		return fmt.Errorf("staged package signature verification failed: %w", err)
	}
	return nil
}

func (m *Manager) verifyStagedForOperation(staged stagedPackage) error {
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if closed {
		return fmt.Errorf("update manager is closed")
	}
	if err := m.verifyStagedPackage(staged); err != nil {
		return fmt.Errorf("staged package verification failed: %w", err)
	}
	m.mu.Lock()
	closed = m.closed
	m.mu.Unlock()
	if closed {
		return fmt.Errorf("update manager is closed")
	}
	return nil
}

func (m *Manager) stagePackage(ctx context.Context, identifier uint64, release Release, pkg Package) (stagedPackage, error) {
	if err := ctx.Err(); err != nil {
		return stagedPackage{}, err
	}
	if m.repository == nil {
		return stagedPackage{}, fmt.Errorf("central update repository is not configured")
	}
	if !m.trust.packageReady() {
		return stagedPackage{}, fmt.Errorf("trusted package public key is not configured")
	}
	if pkg.Size > m.maxPackageBytes {
		return stagedPackage{}, fmt.Errorf("package exceeds the configured size limit")
	}
	if pkg.FileName == "" || pkg.FileName == "." || pkg.FileName == ".." || strings.ContainsAny(pkg.FileName, "/\\") {
		return stagedPackage{}, fmt.Errorf("package filename is unsafe")
	}
	if err := os.MkdirAll(m.stagingRoot, 0700); err != nil {
		return stagedPackage{}, fmt.Errorf("could not create update staging directory: %w", err)
	}
	directory, err := os.MkdirTemp(m.stagingRoot, "package-")
	if err != nil {
		return stagedPackage{}, fmt.Errorf("could not create package staging folder: %w", err)
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(directory)
		}
	}()
	reader, err := m.repository.OpenPackage(ctx, pkg)
	if err != nil {
		return stagedPackage{}, err
	}
	defer reader.Close()
	stagedPath := filepath.Join(directory, pkg.FileName)
	file, err := os.OpenFile(stagedPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return stagedPackage{}, fmt.Errorf("could not create staged package: %w", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = file.Close()
		}
	}()
	hasher := sha256.New()
	writer := &progressWriter{destination: io.MultiWriter(file, hasher)}
	writer.onProgress = func(written int64) {
		m.setProgress(identifier, written, pkg.Size)
	}
	source := &contextReader{ctx: ctx, reader: reader}
	written, copyErr := io.Copy(writer, io.LimitReader(source, m.maxPackageBytes))
	if copyErr != nil {
		return stagedPackage{}, fmt.Errorf("package download failed: %w", copyErr)
	}
	if written > m.maxPackageBytes {
		return stagedPackage{}, fmt.Errorf("package exceeds the configured size limit")
	}
	if written != pkg.Size {
		return stagedPackage{}, fmt.Errorf("package size mismatch: registered %d bytes, received %d", pkg.Size, written)
	}
	// The copy is bounded without maximum+1 overflow. Check for one more byte
	// so a response larger than the signed size cannot be silently truncated.
	var extra [1]byte
	n, readErr := io.ReadFull(source, extra[:])
	if n > 0 {
		return stagedPackage{}, fmt.Errorf("package exceeds the registered size")
	}
	if readErr != io.EOF {
		return stagedPackage{}, fmt.Errorf("could not check package length: %w", readErr)
	}
	if err := file.Sync(); err != nil {
		return stagedPackage{}, fmt.Errorf("could not flush staged package: %w", err)
	}
	if err := file.Close(); err != nil {
		return stagedPackage{}, fmt.Errorf("could not close staged package: %w", err)
	}
	closed = true
	digest := hasher.Sum(nil)
	if err := verifySHA256(pkg.SHA256, digest); err != nil {
		return stagedPackage{}, err
	}
	if err := verifySignature(m.trust.packageKey, m.trust.packageKeyID, pkg.Signature, digest, AlgorithmEd25519SHA256); err != nil {
		return stagedPackage{}, fmt.Errorf("package signature verification failed: %w", err)
	}
	m.setProgress(identifier, written, pkg.Size)
	success = true
	return stagedPackage{
		key: stagedKey(release, pkg), release: cloneRelease(release), pkg: pkg,
		path: stagedPath, dir: directory,
	}, nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(data)
}

type progressWriter struct {
	destination io.Writer
	written     int64
	onProgress  func(int64)
}

func (w *progressWriter) Write(data []byte) (int, error) {
	written, err := w.destination.Write(data)
	w.written += int64(written)
	if written > 0 && w.onProgress != nil {
		w.onProgress(w.written)
	}
	return written, err
}
