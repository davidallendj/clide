package deps

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"davidallendj/clide/internal/config"
)

var registryHTTP = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func ValidateRegistry(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return fmt.Errorf("registry must be an HTTP(S) base URL without credentials, query, or fragment")
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback() {
			return nil
		}
		return fmt.Errorf("plain HTTP is allowed only for a localhost registry; use HTTPS remotely")
	default:
		return fmt.Errorf("registry must use HTTP(S)")
	}
}

type Client struct {
	ProjectDir string
	Registry   string
	Target     Target
}

type Release struct {
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
	Selection
	Dependencies map[string]string `json:"dependencies,omitempty"`
}

type registryStatus struct {
	code         int
	status, path string
}

func (e *registryStatus) Error() string {
	return fmt.Sprintf("registry returned %s for %s", e.status, e.path)
}

func (c Client) fetch(ctx context.Context, endpoint string, limit int64) ([]byte, error) {
	if c.Registry == "" {
		return nil, fmt.Errorf("no registry configured; use clide configure --registry URL")
	}
	if err := ValidateRegistry(c.Registry); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.Registry, "/")+endpoint, nil)
	if err != nil {
		return nil, err
	}
	res, err := registryHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, &registryStatus{res.StatusCode, res.Status, endpoint}
	}
	return readLimited(res.Body, limit)
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("download or file exceeds %d bytes", limit)
	}
	return data, err
}

func archiveEndpoint(name, release string) string {
	return "/v1/packages/" + name + "/" + release + ".zip"
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func (c Client) cachePath(hash string) string {
	return filepath.Join(c.ProjectDir, ".clide-deps", hash+".zip")
}

func (c Client) cache(data []byte, hash string) error {
	path := c.cachePath(hash)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return config.WriteFile(path, data)
}

func (c Client) versions(ctx context.Context, name string) ([]string, error) {
	data, err := c.fetch(ctx, "/v1/packages/"+name+"/versions", maxJSON)
	if err != nil {
		return nil, err
	}
	var versions []string
	if err := decodeJSON(data, &versions); err != nil {
		return nil, fmt.Errorf("invalid registry version index: %w", err)
	}
	order := make(map[string]version)
	var candidates []string
	for _, s := range versions {
		v, err := parseVersion(s)
		if err != nil {
			return nil, err
		}
		if _, exists := order[s]; !exists {
			order[s] = v
			candidates = append(candidates, s)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return order[candidates[j]].less(order[candidates[i]]) })
	return candidates, nil
}

type unavailableRelease struct{ error }

func (c Client) release(ctx context.Context, name, version, want string) (Release, error) {
	data, err := c.archive(ctx, name, version, want)
	if err != nil {
		var status *registryStatus
		if errors.As(err, &status) && status.code == http.StatusNotFound {
			return Release{}, unavailableRelease{err}
		}
		return Release{}, err
	}
	b, err := Inspect(data, name, version)
	if err != nil {
		return Release{}, fmt.Errorf("%s@%s: %w", name, version, err)
	}
	selected, err := b.Select(c.Target)
	if err != nil {
		return Release{}, unavailableRelease{fmt.Errorf("%s@%s: %w", name, version, err)}
	}
	hash := digest(data)
	if want == "" {
		if err := c.cache(data, hash); err != nil {
			return Release{}, err
		}
	}
	return Release{Version: version, SHA256: hash, Selection: selected, Dependencies: b.Manifest.Dependencies}, nil
}

func (c Client) archive(ctx context.Context, name, version, hash string) ([]byte, error) {
	if hash != "" {
		path := c.cachePath(hash)
		f, err := os.Open(path)
		if err == nil {
			data, readErr := readLimited(f, maxArchive)
			f.Close()
			if readErr != nil {
				return nil, readErr
			}
			if digest(data) != hash {
				return nil, fmt.Errorf("checksum mismatch for cached %s@%s; delete %s and retry", name, version, path)
			}
			return data, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	data, err := c.fetch(ctx, archiveEndpoint(name, version), maxArchive)
	if err != nil {
		return nil, err
	}
	if hash != "" {
		if digest(data) != hash {
			return nil, fmt.Errorf("checksum mismatch for %s@%s", name, version)
		}
		if err := c.cache(data, hash); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func (c Client) LockedBundle(ctx context.Context, name string, release Release) (*Bundle, error) {
	data, err := c.archive(ctx, name, release.Version, release.SHA256)
	if err != nil {
		return nil, err
	}
	b, err := Inspect(data, name, release.Version)
	if err != nil {
		return nil, err
	}
	selected, err := b.Select(c.Target)
	if err != nil {
		return nil, err
	}
	if selected != release.Selection {
		return nil, fmt.Errorf("selected artifact differs from clide.lock")
	}
	if !maps.Equal(b.Manifest.Dependencies, release.Dependencies) {
		return nil, fmt.Errorf("package dependencies differ from clide.lock; run clide deps update")
	}
	return b, nil
}
