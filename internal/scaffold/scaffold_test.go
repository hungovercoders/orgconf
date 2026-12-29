package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hungovercoders/orgconf/internal/config"
)

func TestWrite(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "My-Org.config")
	files, err := Write(dir, "", "0.3.0")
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
		if strings.Contains(string(data), "__ORG") {
			t.Errorf("%s has an unfilled placeholder", f)
		}
		if strings.HasSuffix(f, "ci.yml") && !strings.Contains(string(data), "ORGCONF_VERSION: v0.3.0") {
			t.Errorf("CI is not pinned to the tool's version:\n%s", data)
		}
	}
	if _, err := Write(dir, "", "dev"); err == nil {
		t.Error("existing files must not be overwritten")
	}
}

func TestWriteRefusesBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "teams.yaml"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Write(dir, "acme", "dev"); err == nil {
		t.Fatal("want an error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("files were written: %v", entries)
	}
	if _, err := Write(t.TempDir(), "Bad-Name", "dev"); err == nil {
		t.Error("a name that is not snake case must be refused")
	}
}
