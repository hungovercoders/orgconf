// Package scaffold creates a new config repo.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hungovercoders/orgconf/internal/config"
)

//go:embed all:templates
var templates embed.FS

// PlaceholderRepo stands in the README when the GitHub repo isn't known.
const PlaceholderRepo = "OWNER/REPO"

var (
	githubRepo = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+$`)
	originURL  = regexp.MustCompile(`^(?:https://(?:[^@/]+@)?github\.com/|(?:ssh://)?git@github\.com[:/])([^/]+/[^/]+?)(?:\.git)?/?$`)
	notSnake   = regexp.MustCompile(`[^a-z0-9]+`)
	published  = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// Write creates the config repo's files in dir and returns their names. It
// writes nothing if any of them exists. The workflows are pinned to
// toolVersion when that is a published version. The repo is the GitHub
// OWNER/REPO that the README tells people to read; when it is empty, it comes
// from the origin remote, or is left for them to fill in.
func Write(dir, name, repo, toolVersion string) ([]string, error) {
	if name == "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		name = strings.Trim(notSnake.ReplaceAllString(strings.ToLower(filepath.Base(abs)), "_"), "_")
		if !config.IsSnakeCase(name) {
			return nil, fmt.Errorf("can't make a name from the directory %q: pass --name", filepath.Base(abs))
		}
	} else if !config.IsSnakeCase(name) {
		return nil, fmt.Errorf("--name %q must be lower snake case, like example_org", name)
	}
	if repo == "" {
		repo = originRepo(dir)
	} else if !githubRepo.MatchString(repo) {
		return nil, fmt.Errorf("--repo %q must be OWNER/REPO on GitHub, like acme/acme_config", repo)
	}
	if repo == "" {
		repo = PlaceholderRepo
	}
	pin := "latest"
	if published.MatchString(toolVersion) {
		pin = "v" + strings.TrimPrefix(toolVersion, "v")
	}

	root, err := fs.Sub(templates, "templates")
	if err != nil {
		return nil, err
	}
	var files []string
	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if _, err := os.Lstat(filepath.Join(dir, path)); err == nil {
			return fmt.Errorf("%s already exists in %s: nothing was written", path, dir)
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}

	replace := strings.NewReplacer("__ORG_NAME__", name, "__ORGCONF_VERSION__", pin, "__REPO__", repo)
	for _, path := range files {
		data, err := fs.ReadFile(root, path)
		if err != nil {
			return nil, err
		}
		target := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(path, ".githooks/") {
			mode = 0o755
		}
		if err := os.WriteFile(target, []byte(replace.Replace(string(data))), mode); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// originRepo is the GitHub repo that dir is a clone of, if it is the top of one.
func originRepo(dir string) string {
	prefix, err := exec.Command("git", "-C", dir, "rev-parse", "--show-prefix").Output()
	if err != nil || strings.TrimSpace(string(prefix)) != "" {
		return ""
	}
	url, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	if m := originURL.FindStringSubmatch(strings.TrimSpace(string(url))); m != nil && githubRepo.MatchString(m[1]) {
		return m[1]
	}
	return ""
}
