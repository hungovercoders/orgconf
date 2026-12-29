package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// SettingsFile is the file that marks a config directory.
const SettingsFile = "orgconf.yaml"

// Load reads and validates a config directory or a released JSON bundle. When
// the content is invalid the error is Issues, listing every problem found.
func Load(source string) (*Config, error) {
	info, err := os.Stat(source)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return loadDir(source)
	}
	return loadBundle(source)
}

func loadBundle(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{}
	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("%s is not an orgconf bundle: %w", path, err)
	}
	return finish(c, func(string) (string, int) { return filepath.Base(path), 0 })
}

func loadDir(dir string) (*Config, error) {
	if _, err := os.Stat(filepath.Join(dir, SettingsFile)); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no %s in %s: run 'orgconf init' to create a config", SettingsFile, dir)
	}

	var settings struct {
		SchemaVersion int      `yaml:"schema_version"`
		Name          string   `yaml:"name"`
		Roles         []string `yaml:"roles"`
	}
	var domains struct {
		Domains []Domain `yaml:"domains"`
	}
	var teams struct {
		Teams []Team `yaml:"teams"`
	}
	var members struct {
		Members []Member `yaml:"members"`
	}
	var problems struct {
		Problems []Problem `yaml:"problems"`
	}

	type position struct {
		file string
		line int
	}
	positions := map[string]position{}
	var issues Issues
	for _, f := range []struct {
		name string
		into any
	}{
		{SettingsFile, &settings},
		{"domains.yaml", &domains},
		{"teams.yaml", &teams},
		{"members.yaml", &members},
		{"problems.yaml", &problems},
	} {
		data, err := os.ReadFile(filepath.Join(dir, f.name))
		if errors.Is(err, os.ErrNotExist) {
			issues = append(issues, Issue{File: f.name, Message: "file is missing"})
			continue
		}
		if err != nil {
			return nil, err
		}
		root, found := decode(f.name, data, f.into)
		issues = append(issues, found...)
		walk(root, "", func(path string, line int) { positions[path] = position{f.name, line} })
	}
	// References can't be judged while part of the config is unreadable.
	if len(issues) > 0 {
		return nil, issues
	}

	c := &Config{
		SchemaVersion: settings.SchemaVersion,
		Name:          settings.Name,
		Version:       DevVersion,
		Roles:         settings.Roles,
		Domains:       domains.Domains,
		Teams:         teams.Teams,
		Members:       members.Members,
		Problems:      problems.Problems,
	}
	return finish(c, func(path string) (string, int) {
		// A missing field has no line of its own, so point at its parent.
		for p := path; p != ""; p = parentPath(p) {
			if pos, ok := positions[p]; ok {
				return pos.file, pos.line
			}
		}
		return SettingsFile, 0
	})
}

func finish(c *Config, locate func(path string) (string, int)) (*Config, error) {
	if issues := validate(c); len(issues) > 0 {
		for i := range issues {
			issues[i].File, issues[i].Line = locate(issues[i].Path)
		}
		return nil, issues
	}
	c.normalise()
	return c, nil
}

var (
	yamlLine     = regexp.MustCompile(`^(?:yaml: )?line (\d+): `)
	unknownField = regexp.MustCompile(`^field (.+) not found in type .*$`)
	goType       = regexp.MustCompile(` into (?:config\.)?`)
)

// decode reads one YAML file strictly: unknown fields are mistakes, not data.
func decode(file string, data []byte, into any) (*yaml.Node, Issues) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	err := dec.Decode(into)
	if errors.Is(err, io.EOF) { // empty, or only comments
		return nil, nil
	}
	if err == nil {
		var extra yaml.Node
		if dec.Decode(&extra) != io.EOF {
			return nil, Issues{{File: file, Message: "must hold a single YAML document"}}
		}
		var root yaml.Node
		if err = yaml.Unmarshal(data, &root); err == nil {
			return &root, nil
		}
	}

	messages := []string{err.Error()}
	var typeErr *yaml.TypeError
	if errors.As(err, &typeErr) {
		messages = typeErr.Errors
	}
	var issues Issues
	for _, m := range messages {
		issue := Issue{File: file}
		if match := yamlLine.FindStringSubmatch(m); match != nil {
			issue.Line, _ = strconv.Atoi(match[1])
			m = m[len(match[0]):]
		}
		m = unknownField.ReplaceAllString(m, `unknown field "$1"`)
		issue.Message = goType.ReplaceAllString(m, " into ")
		issues = append(issues, issue)
	}
	return nil, issues
}

// walk reports the path and line of every value, such as teams[0].domain.
func walk(n *yaml.Node, path string, visit func(path string, line int)) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.DocumentNode:
		for _, child := range n.Content {
			walk(child, path, visit)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			p := n.Content[i].Value
			if path != "" {
				p = path + "." + p
			}
			visit(p, n.Content[i].Line)
			walk(n.Content[i+1], p, visit)
		}
	case yaml.SequenceNode:
		for i, child := range n.Content {
			p := fmt.Sprintf("%s[%d]", path, i)
			visit(p, child.Line)
			walk(child, p, visit)
		}
	}
}

func parentPath(p string) string {
	for i := len(p) - 1; i > 0; i-- {
		if p[i] == '.' || p[i] == '[' {
			return p[:i]
		}
	}
	return ""
}
