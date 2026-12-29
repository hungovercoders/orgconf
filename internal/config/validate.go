package config

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Issue is one thing wrong with a config, and where it is.
type Issue struct {
	File    string
	Line    int
	Path    string
	Message string
}

func (i Issue) String() string {
	s := i.File
	if i.Line > 0 {
		s += fmt.Sprintf(":%d", i.Line)
	}
	if i.Path != "" {
		s += ": " + i.Path
	}
	return s + ": " + i.Message
}

// Issues is every problem found in a config. It is an error.
type Issues []Issue

func (is Issues) Error() string {
	noun := "problems"
	if len(is) == 1 {
		noun = "problem"
	}
	lines := []string{fmt.Sprintf("config is invalid, %d %s found:", len(is), noun)}
	for _, i := range is {
		lines = append(lines, "  "+i.String())
	}
	return strings.Join(lines, "\n")
}

var (
	snakeCase = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	email     = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// IsSnakeCase reports whether s is lower snake case, such as payments_platform.
func IsSnakeCase(s string) bool { return snakeCase.MatchString(s) }

type validator struct{ issues Issues }

func (v *validator) add(path, format string, args ...any) {
	v.issues = append(v.issues, Issue{Path: path, Message: fmt.Sprintf(format, args...)})
}

// snake checks a required value, and reports whether it is worth checking further.
func (v *validator) snake(path, value string) bool {
	switch {
	case value == "":
		v.add(path, "is required")
	case !IsSnakeCase(value):
		v.add(path, "%q must be lower snake case, like payments_platform", value)
	default:
		return true
	}
	return false
}

// ref checks a required reference to an entry of another kind.
func (v *validator) ref(path, value, kind string, known map[string]string) {
	if !v.snake(path, value) {
		return
	}
	if _, ok := known[value]; !ok {
		v.add(path, "%q is not in %s", value, kind)
	}
}

func validate(c *Config) Issues {
	v := &validator{}
	if c.SchemaVersion != SchemaVersion {
		v.add("schema_version", "is %d, but this version of orgconf reads %d", c.SchemaVersion, SchemaVersion)
		return v.issues
	}
	v.snake("name", c.Name)
	roles := map[string]bool{}
	for i, role := range c.Roles {
		path := fmt.Sprintf("roles[%d]", i)
		if v.snake(path, role) && roles[role] {
			v.add(path, "%q is listed twice", role)
		}
		roles[role] = true
	}

	// The status of every entry by kind and id, for checking references.
	known := map[string]map[string]string{}
	for _, kind := range Kinds {
		known[kind] = map[string]string{}
		for i, e := range c.Common(kind) {
			path := fmt.Sprintf("%s[%d].id", kind, i)
			if v.snake(path, e.ID) {
				if _, dup := known[kind][e.ID]; dup {
					v.add(path, "%q is already used in %s", e.ID, kind)
				}
			}
			known[kind][e.ID] = e.Status
		}
	}
	for _, kind := range Kinds {
		for i, e := range c.Common(kind) {
			v.common(fmt.Sprintf("%s[%d]", kind, i), kind, e, known[kind])
		}
	}

	for i, t := range c.Teams {
		v.ref(fmt.Sprintf("teams[%d].domain", i), t.Domain, "domains", known["domains"])
	}
	for i, m := range c.Members {
		v.member(fmt.Sprintf("members[%d]", i), m, roles, known["teams"])
	}
	for i, p := range c.Problems {
		v.ref(fmt.Sprintf("problems[%d].domain", i), p.Domain, "domains", known["domains"])
		for j, team := range p.Teams {
			path := fmt.Sprintf("problems[%d].teams[%d]", i, j)
			v.ref(path, team, "teams", known["teams"])
			if slices.Contains(p.Teams[:j], team) {
				v.add(path, "%q is listed twice", team)
			}
		}
	}
	return v.issues
}

func (v *validator) common(path, kind string, e *Common, known map[string]string) {
	// Members may leave their name out, to keep personal data to a minimum.
	if strings.TrimSpace(e.Name) == "" && kind != "members" {
		v.add(path+".name", "is required")
	}
	if e.Status != "" && e.Status != StatusActive && e.Status != StatusDeprecated {
		v.add(path+".status", "%q must be %s or %s", e.Status, StatusActive, StatusDeprecated)
	}
	if e.ReplacedBy != "" {
		p := path + ".replaced_by"
		v.ref(p, e.ReplacedBy, kind, known)
		if e.Status != StatusDeprecated {
			v.add(p, "is only for an entry whose status is %s", StatusDeprecated)
		} else if known[e.ReplacedBy] == StatusDeprecated {
			// This also rules out an entry replacing itself, and loops.
			v.add(p, "%q is deprecated itself: name the entry to use now", e.ReplacedBy)
		}
	}
	for _, key := range sortedKeys(e.Links) {
		p := path + ".links." + key
		v.snake(p, key)
		u, err := url.Parse(e.Links[key])
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			v.add(p, "%q must be an http or https URL", e.Links[key])
		}
	}
}

func (v *validator) member(path string, m Member, roles map[string]bool, teams map[string]string) {
	for _, key := range sortedKeys(m.Handles) {
		p := path + ".handles." + key
		v.snake(p, key)
		switch h := m.Handles[key]; {
		case h == "" || strings.ContainsAny(h, " \t\r\n"):
			v.add(p, "%q must be a handle without spaces", h)
		case email.MatchString(h):
			v.add(p, "must not be an email address: released config is hard to take back")
		}
	}
	if len(m.Teams) == 0 {
		v.add(path+".teams", "needs at least one team")
	}
	seen := map[string]bool{}
	for i, t := range m.Teams {
		p := fmt.Sprintf("%s.teams[%d]", path, i)
		v.ref(p+".team", t.Team, "teams", teams)
		if seen[t.Team] {
			v.add(p+".team", "%q is listed twice", t.Team)
		}
		seen[t.Team] = true
		if v.snake(p+".role", t.Role) && !roles[t.Role] {
			v.add(p+".role", "%q is not in roles in %s", t.Role, SettingsFile)
		}
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
