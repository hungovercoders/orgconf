// Package source works out where config is read from: local files, a released
// bundle on disk, or a GitHub release, and remembers a person's default.
package source

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hungovercoders/orgconf/internal/config"
)

// EnvVar names the source to use when --source is not given.
const EnvVar = "ORGCONF_SOURCE"

const githubPrefix = "github:"

var githubSpec = regexp.MustCompile(`^github:([A-Za-z0-9][A-Za-z0-9-]*)/([A-Za-z0-9._-]+?)(?:@(.+))?$`)

// Loaded is a config and a description of where it came from.
type Loaded struct {
	Config *config.Config
	From   string
	// Warning is set when the config may be out of date.
	Warning string
}

// Resolve picks the source to read: the flag, the environment variable, the
// current directory if it holds a config, then the saved default.
func Resolve(flag string) (string, error) {
	if flag != "" {
		return flag, nil
	}
	if env := os.Getenv(EnvVar); env != "" {
		return env, nil
	}
	if _, err := os.Stat(config.SettingsFile); err == nil {
		return ".", nil
	}
	saved, err := Default()
	if err != nil {
		return "", err
	}
	if saved == "" {
		return "", errors.New("no config here and no default set: run 'orgconf use github:OWNER/REPO' to read a released config, or 'orgconf init' to create one")
	}
	return saved, nil
}

// Load reads a source: a directory, a bundle file, or github:OWNER/REPO with
// an optional @VERSION.
func Load(spec string) (*Loaded, error) {
	if !strings.HasPrefix(spec, githubPrefix) {
		c, err := config.Load(spec)
		if err != nil {
			return nil, err
		}
		from := "local files in " + spec
		if info, err := os.Stat(spec); err == nil && !info.IsDir() {
			from = fmt.Sprintf("%s v%s from %s", c.Name, c.Version, spec)
		}
		return &Loaded{Config: c, From: from}, nil
	}
	repo, err := parseGitHub(spec)
	if err != nil {
		return nil, err
	}
	cache, err := cacheDir()
	if err != nil {
		return nil, err
	}
	return newClient(cache).load(repo)
}

type githubRepo struct {
	owner, name string
	version     string // without a v, or empty for the latest
}

func (r githubRepo) String() string { return githubPrefix + r.owner + "/" + r.name }

func parseGitHub(spec string) (githubRepo, error) {
	m := githubSpec.FindStringSubmatch(spec)
	if m == nil || m[2] == "." || m[2] == ".." {
		return githubRepo{}, fmt.Errorf("%q is not a GitHub source: use github:OWNER/REPO or github:OWNER/REPO@v1.2.0", spec)
	}
	r := githubRepo{owner: m[1], name: m[2]}
	if m[3] != "" {
		v, err := config.ParseVersion(m[3])
		if err != nil {
			return githubRepo{}, err
		}
		r.version = v
	}
	return r, nil
}

// Default returns the saved default source, or nothing if there is none.
func Default() (string, error) {
	path, err := defaultFile()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return strings.TrimSpace(string(data)), err
}

// SetDefault saves the default source. A local path is saved in full, so that
// it works from any directory.
func SetDefault(spec string) (string, error) {
	if !strings.HasPrefix(spec, githubPrefix) {
		abs, err := filepath.Abs(spec)
		if err != nil {
			return "", err
		}
		spec = abs
	}
	path, err := defaultFile()
	if err != nil {
		return "", err
	}
	return spec, writeFile(path, []byte(spec+"\n"))
}

// ClearDefault forgets the saved default source.
func ClearDefault() error {
	path, err := defaultFile()
	if err != nil {
		return err
	}
	if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func defaultFile() (string, error) {
	dir, err := home(os.UserConfigDir)
	return filepath.Join(dir, "default_source"), err
}

func cacheDir() (string, error) {
	dir, err := home(os.UserCacheDir)
	return filepath.Join(dir, "releases"), err
}

// home is ORGCONF_HOME, or orgconf's directory in the system's usual place.
func home(system func() (string, error)) (string, error) {
	if dir := os.Getenv("ORGCONF_HOME"); dir != "" {
		return dir, nil
	}
	dir, err := system()
	return filepath.Join(dir, "orgconf"), err
}

// writeFile replaces a file in one step, so that a reader never sees half of
// it. Config can hold people's names, so only the user can read it.
func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
