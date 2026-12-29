package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hungovercoders/orgconf/internal/config"
)

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "My-Org.config")
	files, err := Write(dir, "", "acme/acme_config", "0.3.0")
	if err != nil {
		t.Fatal(err)
	}
	c, err := config.Load(dir)
	if err != nil {
		t.Fatalf("a new config repo must be valid: %v", err)
	}
	if c.Name != "my_org_config" {
		t.Errorf("name is %q", c.Name)
	}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "__") {
			t.Errorf("%s has an unfilled placeholder", f)
		}
		if f == "README.md" && !strings.Contains(string(data), "orgconf use github:acme/acme_config\n") {
			t.Errorf("README does not say how to read this config:\n%s", data)
		}
		if strings.HasSuffix(f, "ci.yml") && !strings.Contains(string(data), "ORGCONF_VERSION: v0.3.0") {
			t.Errorf("CI is not pinned to the tool's version:\n%s", data)
		}
	}
	if _, err := Write(dir, "", "", "dev"); err == nil {
		t.Error("existing files must not be overwritten")
	}
}

func TestWriteRefusesBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "teams.yaml"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(dir, "acme", "", "dev"); err == nil {
		t.Fatal("want an error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("files were written: %v", entries)
	}
	if _, err := Write(t.TempDir(), "Bad-Name", "", "dev"); err == nil {
		t.Error("a name that is not snake case must be refused")
	}
}

func TestOriginRepo(t *testing.T) {
	for url, want := range map[string]string{
		"https://github.com/acme/config.git":         "acme/config",
		"https://user:secret@github.com/acme/config": "acme/config",
		"git@github.com:acme/config.git":             "acme/config",
		"ssh://git@github.com/acme/config.git":       "acme/config",
		"https://gitlab.com/acme/config.git":         "",
	} {
		dir := t.TempDir()
		for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", url}} {
			if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		if got := originRepo(dir); got != want {
			t.Errorf("%s gives %q, want %q", url, got, want)
		}
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		if got := originRepo(sub); got != "" {
			t.Errorf("a subdirectory is not the repo, got %q", got)
		}
	}
}
