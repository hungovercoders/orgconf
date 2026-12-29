package source

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/hungovercoders/orgconf/internal/config"
)

const maxAsset = 64 << 20

// apiURL is GitHub's API. Tests replace it.
var apiURL = "https://api.github.com"

// errUnavailable marks a failure that says nothing about the release itself,
// so a copy from an earlier run is still worth using.
var errUnavailable = errors.New("GitHub is unavailable")

type client struct {
	http  *http.Client
	cache string
	token func() string
}

func newClient(cache string) *client {
	return &client{http: &http.Client{Timeout: 30 * time.Second}, cache: cache, token: githubToken}
}

// githubToken finds the person's GitHub login, if they have one.
func githubToken() string {
	for _, name := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if t := os.Getenv(name); t != "" {
			return t
		}
	}
	out, err := exec.Command("gh", "auth", "token", "--hostname", "github.com").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

type releaseInfo struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"assets"`
}

// load reads a release, keeping a copy. A pinned version that is already
// here needs no network; the latest is looked up every time.
func (c *client) load(repo githubRepo) (*Loaded, error) {
	dir := filepath.Join(c.cache, repo.owner, repo.name)
	latestFile := filepath.Join(dir, "latest")
	if repo.version != "" {
		if _, err := os.Stat(bundlePath(dir, repo.version)); err == nil {
			return read(repo, dir, repo.version, "")
		}
	}

	version, err := c.download(repo, dir)
	if err != nil {
		if repo.version == "" && errors.Is(err, errUnavailable) {
			if kept, readErr := os.ReadFile(latestFile); readErr == nil {
				if v, parseErr := config.ParseVersion(strings.TrimSpace(string(kept))); parseErr == nil {
					return read(repo, dir, v, fmt.Sprintf("couldn't check for a newer release, so this may be out of date (%v)", err))
				}
			}
		}
		return nil, err
	}
	if repo.version == "" {
		if err := writeFile(latestFile, []byte(version+"\n")); err != nil {
			return nil, err
		}
	}
	return read(repo, dir, version, "")
}

func bundlePath(dir, version string) string {
	return filepath.Join(dir, "v"+version, config.BundleFile)
}

func read(repo githubRepo, dir, version, warning string) (*Loaded, error) {
	conf, err := config.Load(bundlePath(dir, version))
	if err != nil {
		return nil, fmt.Errorf("%s@v%s: %w", repo, version, err)
	}
	which := "pinned"
	if repo.version == "" {
		which = "latest"
	}
	return &Loaded{
		Config:  conf,
		From:    fmt.Sprintf("%s v%s (%s) from %s", conf.Name, version, which, repo),
		Warning: warning,
	}, nil
}

// download fetches the release's bundle unless it is already here, and
// returns its version.
func (c *client) download(repo githubRepo, dir string) (string, error) {
	token := c.token()
	base := fmt.Sprintf("%s/repos/%s/%s/releases/", apiURL, repo.owner, repo.name)
	which := "latest"
	if repo.version != "" {
		which = "tags/v" + repo.version
	}
	data, err := c.get(base+which, "application/vnd.github+json", token)
	if errors.Is(err, errNotFound) {
		what := "has no releases"
		if repo.version != "" {
			what = "has no release v" + repo.version
		}
		hint := "you may not have access to it"
		if token == "" {
			hint = "if it is private, run 'gh auth login' or set GH_TOKEN"
		}
		return "", fmt.Errorf("%s was not found or %s: %s", repo, what, hint)
	}
	if err != nil {
		return "", err
	}
	var info releaseInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return "", fmt.Errorf("%w: unexpected answer: %v", errUnavailable, err)
	}
	version, err := config.ParseVersion(info.TagName)
	if err != nil {
		return "", fmt.Errorf("%s: release tag %w", repo, err)
	}
	if _, err := os.Stat(bundlePath(dir, version)); err == nil {
		return version, nil
	}

	asset := func(name string) ([]byte, error) {
		for _, a := range info.Assets {
			if a.Name == name {
				return c.get(fmt.Sprintf("%sassets/%d", base, a.ID), "application/octet-stream", token)
			}
		}
		return nil, fmt.Errorf("release v%s of %s has no %s: is it an orgconf config repo?", version, repo, name)
	}
	bundle, err := asset(config.BundleFile)
	if err != nil {
		return "", err
	}
	sums, err := asset(config.ChecksumsFile)
	if err != nil {
		return "", err
	}
	want := fmt.Sprintf("%x  %s", sha256.Sum256(bundle), config.BundleFile)
	if !slices.Contains(strings.Split(strings.ReplaceAll(string(sums), "\r\n", "\n"), "\n"), want) {
		return "", fmt.Errorf("%s in release v%s of %s does not match its checksum", config.BundleFile, version, repo)
	}
	return version, writeFile(bundlePath(dir, version), bundle)
}

var errNotFound = errors.New("not found")

func (c *client) get(url, accept, token string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "orgconf")
	if token != "" {
		// Go drops this header when GitHub redirects to its download host.
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errUnavailable, err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusOK:
	case res.StatusCode == http.StatusNotFound:
		return nil, errNotFound
	case res.StatusCode == http.StatusUnauthorized:
		return nil, errors.New("GitHub refused your login: run 'gh auth login', or check GH_TOKEN")
	case res.StatusCode == http.StatusTooManyRequests,
		res.StatusCode == http.StatusForbidden && res.Header.Get("X-RateLimit-Remaining") == "0":
		return nil, fmt.Errorf("%w: too many requests; logging in with 'gh auth login' raises the limit", errUnavailable)
	case res.StatusCode >= 500:
		return nil, fmt.Errorf("%w: %s", errUnavailable, res.Status)
	default:
		return nil, fmt.Errorf("GitHub answered %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxAsset+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errUnavailable, err)
	}
	if len(data) > maxAsset {
		return nil, errors.New("the release file is too large")
	}
	return data, nil
}
