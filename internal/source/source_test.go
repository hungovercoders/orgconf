package source

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hungovercoders/orgconf/internal/config"
)

func bundle(version string) []byte {
	return fmt.Appendf(nil, `{"schema_version":1,"name":"acme","version":%q,"roles":[],"domains":[],"teams":[],"members":[],"problems":[]}`, version)
}

// fakeGitHub serves releases of acme/config to anyone with the token.
type fakeGitHub struct {
	latest   string
	releases map[string][]byte
	sums     string // overrides the right checksums
	status   int    // overrides every answer
	calls    int
}

func (g *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.calls++
	if g.status != 0 {
		w.WriteHeader(g.status)
		return
	}
	path, ok := strings.CutPrefix(r.URL.Path, "/repos/acme/config/releases/")
	if !ok || r.Header.Get("Authorization") != "Bearer secret" {
		http.NotFound(w, r)
		return
	}
	versions := []string{"1.0.0", "1.1.0"}
	var id int
	if n, _ := fmt.Sscanf(path, "assets/%d", &id); n == 1 {
		if r.Header.Get("Accept") != "application/octet-stream" {
			w.WriteHeader(http.StatusNotAcceptable)
			return
		}
		data := g.releases[versions[id/10]]
		if id%10 == 1 {
			sums := g.sums
			if sums == "" {
				sums = fmt.Sprintf("%x  orgconf.json\n", sha256.Sum256(data))
			}
			data = []byte(sums)
		}
		_, _ = w.Write(data)
		return
	}
	version := strings.TrimPrefix(path, "tags/v")
	if path == "latest" {
		version = g.latest
	}
	for i, v := range versions {
		if v == version && g.releases[v] != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v" + v, "assets": []map[string]any{
				{"id": i * 10, "name": "orgconf.json"}, {"id": i*10 + 1, "name": "checksums.txt"},
			}})
			return
		}
	}
	http.NotFound(w, r)
}

func setup(t *testing.T) *fakeGitHub {
	t.Helper()
	g := &fakeGitHub{latest: "1.0.0", releases: map[string][]byte{"1.0.0": bundle("1.0.0"), "1.1.0": bundle("1.1.0")}}
	server := httptest.NewServer(g)
	old := apiURL
	apiURL = server.URL
	t.Cleanup(func() { apiURL = old; server.Close() })
	t.Setenv("ORGCONF_HOME", t.TempDir())
	t.Setenv("GH_TOKEN", "secret")
	t.Setenv(EnvVar, "")
	return g
}

func mustLoad(t *testing.T, spec, version string) *Loaded {
	t.Helper()
	l, err := Load(spec)
	if err != nil {
		t.Fatal(err)
	}
	if l.Config.Version != version {
		t.Fatalf("got version %s, want %s", l.Config.Version, version)
	}
	return l
}

func TestLatestFollowsReleases(t *testing.T) {
	g := setup(t)
	if l := mustLoad(t, "github:acme/config", "1.0.0"); l.From != "acme v1.0.0 (latest) from github:acme/config" {
		t.Errorf("from is %q", l.From)
	}
	g.latest = "1.1.0"
	mustLoad(t, "github:acme/config", "1.1.0")

	g.calls = 0
	mustLoad(t, "github:acme/config", "1.1.0")
	if g.calls != 1 {
		t.Errorf("a release already here took %d calls, want 1 to check for a newer one", g.calls)
	}
}

func TestPinnedStaysPutAndWorksOffline(t *testing.T) {
	g := setup(t)
	g.latest = "1.1.0"
	mustLoad(t, "github:acme/config@v1.0.0", "1.0.0")
	g.calls = 0
	mustLoad(t, "github:acme/config@1.0.0", "1.0.0")
	if g.calls != 0 {
		t.Errorf("a pinned release already here took %d calls", g.calls)
	}
}

func TestUnavailableFallsBackWithWarning(t *testing.T) {
	g := setup(t)
	g.status = http.StatusBadGateway
	if _, err := Load("github:acme/config"); err == nil {
		t.Fatal("want an error with nothing kept")
	}
	g.status = 0
	mustLoad(t, "github:acme/config", "1.0.0")
	g.status = http.StatusBadGateway
	if l := mustLoad(t, "github:acme/config", "1.0.0"); !strings.Contains(l.Warning, "out of date") {
		t.Errorf("warning is %q", l.Warning)
	}
	// Losing access is not the same as being offline.
	for _, status := range []int{http.StatusNotFound, http.StatusUnauthorized, http.StatusForbidden} {
		g.status = status
		if _, err := Load("github:acme/config"); err == nil {
			t.Errorf("status %d must not fall back to the kept copy", status)
		}
	}
}

func TestBadReleases(t *testing.T) {
	g := setup(t)
	if _, err := Load("github:acme/config@2.0.0"); err == nil || !strings.Contains(err.Error(), "no release v2.0.0") {
		t.Errorf("got %v", err)
	}
	g.sums = "0000  orgconf.json\n"
	if _, err := Load("github:acme/config"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("got %v", err)
	}
	g.sums = ""
	mustLoad(t, "github:acme/config", "1.0.0") // the bad download was not kept
	for _, spec := range []string{"github:", "github:acme", "github:acme/..", "github:acme/a/b", "github:acme/config@latest", "github:acme/config@../x"} {
		if _, err := Load(spec); err == nil {
			t.Errorf("%q should be refused", spec)
		}
	}
}

func TestResolveOrder(t *testing.T) {
	setup(t)
	dir := t.TempDir()
	t.Chdir(dir)
	want := func(flag, want string) {
		t.Helper()
		if got, err := Resolve(flag); err != nil || got != want {
			t.Errorf("got %q, %v; want %q", got, err, want)
		}
	}
	if _, err := Resolve(""); err == nil || !strings.Contains(err.Error(), "orgconf use") {
		t.Errorf("got %v", err)
	}
	if _, err := SetDefault("github:acme/config"); err != nil {
		t.Fatal(err)
	}
	want("", "github:acme/config")
	if err := os.WriteFile(filepath.Join(dir, config.SettingsFile), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	want("", ".")
	t.Setenv(EnvVar, "from_env")
	want("", "from_env")
	want("from_flag", "from_flag")
}

func TestDefault(t *testing.T) {
	setup(t)
	if saved, err := SetDefault("relative"); err != nil || !filepath.IsAbs(saved) {
		t.Errorf("got %q, %v; a local default must be a full path", saved, err)
	}
	for range 2 {
		if err := ClearDefault(); err != nil {
			t.Error(err)
		}
	}
	if saved, err := Default(); err != nil || saved != "" {
		t.Errorf("got %q, %v", saved, err)
	}
}
