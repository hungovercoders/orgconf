package config

import (
	"crypto/sha256"
	_ "embed" // for the schema
	"fmt"
	"os"
	"path/filepath"
)

// Schema is the JSON Schema of a released bundle.
//
//go:embed orgconf.schema.json
var Schema []byte

// The files a release is made of.
const (
	BundleFile    = "orgconf.json"
	SchemaFile    = "orgconf.schema.json"
	ChecksumsFile = "checksums.txt"
)

// Export writes the bundle, its schema and their checksums to dir.
func Export(c *Config, dir string) error {
	bundle, err := ToJSON(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sums := ""
	for _, f := range []struct {
		name string
		data []byte
	}{{BundleFile, bundle}, {SchemaFile, Schema}} {
		if err := os.WriteFile(filepath.Join(dir, f.name), f.data, 0o644); err != nil {
			return err
		}
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(f.data), f.name)
	}
	return os.WriteFile(filepath.Join(dir, ChecksumsFile), []byte(sums), 0o644)
}
