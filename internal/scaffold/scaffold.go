// Package scaffold creates a new config repo.
package scaffold

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hungovercoders/orgconf/internal/config"
)

//go:embed all:templates
var templates embed.FS

var (
	notSnake  = regexp.MustCompile(`[^a-z0-9]+`)
	published = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// Write creates the config repo's files in dir and returns their names. It
// writes nothing if any of them exists. The workflows are pinned to
// toolVersion when that is a published version.
func Write(dir, name, toolVersion string) ([]string, error) {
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

	replace := strings.NewReplacer("__ORG_NAME__", name, "__ORGCONF_VERSION__", pin)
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
