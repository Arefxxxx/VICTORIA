package update

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultMaxManifestBytes int64 = 4 << 20
	DefaultMaxPackageBytes  int64 = 4 << 30
)

// Repository supplies signed metadata and package bytes. Implementations must
// not execute packages and must honor context cancellation.
type Repository interface {
	ReadManifest(context.Context) ([]byte, error)
	OpenPackage(context.Context, Package) (io.ReadCloser, error)
}

// HTTPRepository reads one HTTPS central repository. Redirects and package
// URLs are restricted to the same origin; plain HTTP is never accepted.
type HTTPRepository struct {
	base             *url.URL
	client           *http.Client
	maxManifestBytes int64
}

func NewHTTPRepository(rawBaseURL string, client *http.Client) (*HTTPRepository, error) {
	base, err := url.Parse(strings.TrimSpace(rawBaseURL))
	if err != nil {
		return nil, fmt.Errorf("update repository URL is invalid: %w", err)
	}
	if base.Scheme != "https" || base.Host == "" || base.User != nil {
		return nil, fmt.Errorf("update repository must use HTTPS without embedded credentials")
	}
	if base.RawQuery != "" || base.Fragment != "" {
		return nil, fmt.Errorf("update repository URL cannot contain a query or fragment")
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Minute}
	}
	clientCopy := *client
	clientCopy.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("too many update repository redirects")
		}
		if request.URL.Scheme != "https" || request.URL.User != nil || !sameOrigin(request.URL, base) {
			return fmt.Errorf("update repository redirect left the trusted HTTPS origin")
		}
		return nil
	}
	return &HTTPRepository{base: base, client: &clientCopy, maxManifestBytes: DefaultMaxManifestBytes}, nil
}

func sameOrigin(candidate, base *url.URL) bool {
	return candidate.Scheme == "https" && strings.EqualFold(candidate.Host, base.Host)
}

func (r *HTTPRepository) ReadManifest(ctx context.Context) ([]byte, error) {
	manifestURL := *r.base
	manifestURL.Path = strings.TrimRight(manifestURL.Path, "/") + "/manifest/index.json"
	manifestURL.RawPath = ""
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("could not read central update manifest: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("central update manifest returned HTTP %s", response.Status)
	}
	return readLimited(response.Body, r.maxManifestBytes)
}

func (r *HTTPRepository) OpenPackage(ctx context.Context, pkg Package) (io.ReadCloser, error) {
	packageURL, err := r.packageURL(pkg)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, packageURL.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("could not download update package: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("update package returned HTTP %s", response.Status)
	}
	if response.Request != nil && response.Request.URL != nil {
		if _, err := r.packageURL(Package{URL: response.Request.URL.String(), Platform: pkg.Platform}); err != nil {
			response.Body.Close()
			return nil, fmt.Errorf("update package redirect left the allowed repository path: %w", err)
		}
	}
	return response.Body, nil
}

func (r *HTTPRepository) packageURL(pkg Package) (*url.URL, error) {
	raw := pkg.URL
	if raw == "" {
		raw = pkg.Path
	}
	if raw == "" {
		return nil, fmt.Errorf("package has no URL or path")
	}
	reference, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("package URL is invalid: %w", err)
	}
	resolved := r.base.ResolveReference(reference)
	if resolved.User != nil {
		return nil, fmt.Errorf("package URL cannot contain embedded credentials")
	}
	if resolved.RawQuery != "" || resolved.Fragment != "" {
		return nil, fmt.Errorf("package URL cannot contain a query or fragment")
	}
	if !sameOrigin(resolved, r.base) {
		return nil, fmt.Errorf("package URL must remain on the central repository origin")
	}
	if strings.Contains(resolved.Path, "\\") {
		return nil, fmt.Errorf("package URL contains an unsafe path separator")
	}
	escapedPath := resolved.EscapedPath()
	lowerEscapedPath := strings.ToLower(escapedPath)
	if strings.Contains(lowerEscapedPath, "%2f") || strings.Contains(lowerEscapedPath, "%5c") {
		return nil, fmt.Errorf("package URL contains an encoded path separator")
	}
	decodedPath, err := url.PathUnescape(escapedPath)
	if err != nil {
		return nil, fmt.Errorf("package URL path is invalid: %w", err)
	}
	for _, segment := range strings.Split(decodedPath, "/") {
		if segment == "." || segment == ".." {
			return nil, fmt.Errorf("package URL contains a dot path segment")
		}
	}
	for _, character := range decodedPath {
		if character < 0x20 || character == 0x7f {
			return nil, fmt.Errorf("package URL contains a control character")
		}
	}
	basePath := strings.TrimRight(r.base.Path, "/") + "/"
	if !strings.HasPrefix(resolved.Path, basePath) {
		return nil, fmt.Errorf("package path is outside the central update repository")
	}
	relative := strings.TrimPrefix(resolved.Path, basePath)
	cleanRelative := path.Clean(relative)
	if cleanRelative != relative || cleanRelative == ".." || strings.HasPrefix(cleanRelative, "../") {
		return nil, fmt.Errorf("package URL contains an unsafe path")
	}
	if !packageDirectoryAllowed(cleanRelative, pkg.Platform) {
		return nil, fmt.Errorf("package must be stored under an allowed release or patch directory for its platform")
	}
	return resolved, nil
}

func packageDirectoryAllowed(relative string, platform Platform) bool {
	roots := []string{"releases/", "patches/"}
	if isSupportedPlatform(platform) {
		prefix := "platforms/" + string(platform) + "/"
		roots = append(roots, prefix+"releases/", prefix+"patches/")
	}
	for _, root := range roots {
		if strings.HasPrefix(relative, root) && len(relative) > len(root) {
			return true
		}
	}
	return false
}

// LocalRepository reads the same central layout from a local directory. It is
// useful for maintainer validation and offline signed repositories.
type LocalRepository struct {
	root             string
	maxManifestBytes int64
}

func NewLocalRepository(root string) (*LocalRepository, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("local update repository path is invalid: %w", err)
	}
	return &LocalRepository{root: absolute, maxManifestBytes: DefaultMaxManifestBytes}, nil
}

func (r *LocalRepository) ReadManifest(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	manifestPath, err := r.resolve("manifest/index.json")
	if err != nil {
		return nil, err
	}
	file, err := os.Open(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("could not read local central update manifest: %w", err)
	}
	defer file.Close()
	return readLimited(file, r.maxManifestBytes)
}

func (r *LocalRepository) OpenPackage(ctx context.Context, pkg Package) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if pkg.Path == "" {
		return nil, fmt.Errorf("local repository packages require a relative path")
	}
	if strings.Contains(pkg.Path, "\\") || filepath.IsAbs(pkg.Path) {
		return nil, fmt.Errorf("local package path must be a relative slash-separated path")
	}
	for _, character := range pkg.Path {
		if character < 0x20 || character == 0x7f {
			return nil, fmt.Errorf("local package path contains a control character")
		}
	}
	clean := path.Clean(pkg.Path)
	if clean != pkg.Path || clean == ".." || strings.HasPrefix(clean, "../") || !packageDirectoryAllowed(clean, pkg.Platform) {
		return nil, fmt.Errorf("local package path is outside an allowed release or patch directory")
	}
	packagePath, err := r.resolvePackage(clean, pkg.Platform)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(packagePath)
	if err != nil {
		return nil, fmt.Errorf("could not open local update package: %w", err)
	}
	return file, nil
}

func (r *LocalRepository) resolve(relative string) (string, error) {
	root, err := filepath.EvalSymlinks(r.root)
	if err != nil {
		return "", fmt.Errorf("could not resolve local update repository: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(relative)))
	if err != nil {
		return "", fmt.Errorf("could not resolve local update file: %w", err)
	}
	relativeToRoot, err := filepath.Rel(root, resolved)
	if err != nil || filepath.IsAbs(relativeToRoot) || relativeToRoot == ".." || strings.HasPrefix(relativeToRoot, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("local update file escapes the repository root")
	}
	return resolved, nil
}

func (r *LocalRepository) resolvePackage(relative string, platform Platform) (string, error) {
	resolved, err := r.resolve(relative)
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(r.root)
	if err != nil {
		return "", fmt.Errorf("could not resolve local update repository: %w", err)
	}
	directories := []string{"releases", "patches"}
	if isSupportedPlatform(platform) {
		prefix := filepath.Join("platforms", string(platform))
		directories = append(directories, filepath.Join(prefix, "releases"), filepath.Join(prefix, "patches"))
	}
	for _, directory := range directories {
		allowedRoot := filepath.Join(root, directory)
		relativeToAllowed, relErr := filepath.Rel(allowedRoot, resolved)
		if relErr == nil && !filepath.IsAbs(relativeToAllowed) && relativeToAllowed != ".." && !strings.HasPrefix(relativeToAllowed, ".."+string(os.PathSeparator)) {
			return resolved, nil
		}
	}
	return "", fmt.Errorf("local package symlink resolves outside an allowed release or patch directory")
}

func readLimited(reader io.Reader, maximum int64) ([]byte, error) {
	if maximum <= 0 {
		maximum = DefaultMaxManifestBytes
	}
	data, err := io.ReadAll(io.LimitReader(reader, maximum))
	if err != nil {
		return nil, err
	}
	var extra [1]byte
	n, readErr := io.ReadFull(reader, extra[:])
	if n > 0 {
		return nil, fmt.Errorf("repository response exceeds the %d byte limit", maximum)
	}
	if readErr != io.EOF {
		return nil, readErr
	}
	return data, nil
}
