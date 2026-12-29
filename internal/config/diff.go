package config

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Bump is the part of a semantic version that a change calls for.
type Bump int

// The bumps, smallest first.
const (
	None Bump = iota
	Patch
	Minor
	Major
)

func (b Bump) String() string { return [...]string{"none", "patch", "minor", "major"}[b] }

// MarshalText makes a Bump its name in JSON.
func (b Bump) MarshalText() ([]byte, error) { return []byte(b.String()), nil }

// Change is one difference between two configs.
type Change struct {
	Kind   string   `json:"kind"`
	ID     string   `json:"id"`
	Change string   `json:"change"` // added, removed or changed
	Fields []string `json:"fields,omitempty"`
	Bump   Bump     `json:"bump"`
}

func (c Change) String() string {
	s := fmt.Sprintf("%s: %s %s %s", c.Bump, c.Change, c.Kind, c.ID)
	if len(c.Fields) > 0 {
		s += " (" + strings.Join(c.Fields, ", ") + ")"
	}
	return s
}

// textFields only describe an entry. Changing any other field changes what
// the entry means or how it relates to others.
var textFields = []string{"name", "description", "links", "handles"}

// Diff lists the changes from one config to another, and the bump they call for.
func Diff(from, to *Config) ([]Change, Bump, error) {
	changes := []Change{}
	if from.Name != to.Name {
		changes = append(changes, Change{Kind: "name", ID: to.Name, Change: "changed", Bump: Major})
	}
	for _, role := range from.Roles {
		if !slices.Contains(to.Roles, role) {
			changes = append(changes, Change{Kind: "roles", ID: role, Change: "removed", Bump: Major})
		}
	}
	for _, role := range to.Roles {
		if !slices.Contains(from.Roles, role) {
			changes = append(changes, Change{Kind: "roles", ID: role, Change: "added", Bump: Minor})
		}
	}
	for _, kind := range Kinds {
		before, err := fieldsByID(from, kind)
		if err != nil {
			return nil, None, err
		}
		after, err := fieldsByID(to, kind)
		if err != nil {
			return nil, None, err
		}
		for _, e := range from.Common(kind) {
			if after[e.ID] == nil {
				changes = append(changes, Change{Kind: kind, ID: e.ID, Change: "removed", Bump: Major})
			}
		}
		for _, e := range to.Common(kind) {
			if before[e.ID] == nil {
				changes = append(changes, Change{Kind: kind, ID: e.ID, Change: "added", Bump: Minor})
			} else if fields, bump := changedFields(before[e.ID], after[e.ID]); bump > None {
				changes = append(changes, Change{Kind: kind, ID: e.ID, Change: "changed", Fields: fields, Bump: bump})
			}
		}
	}
	bump := None
	for _, c := range changes {
		bump = max(bump, c.Bump)
	}
	return changes, bump, nil
}

func fieldsByID(c *Config, kind string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	for i, e := range c.Common(kind) {
		data, err := json.Marshal(c.Entries(kind)[i])
		if err != nil {
			return nil, err
		}
		fields := map[string]any{}
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		out[e.ID] = fields
	}
	return out, nil
}

func changedFields(before, after map[string]any) ([]string, Bump) {
	names := map[string]string{}
	for k := range before {
		names[k] = k
	}
	for k := range after {
		names[k] = k
	}
	var fields []string
	bump := None
	for _, k := range sortedKeys(names) {
		if reflect.DeepEqual(before[k], after[k]) {
			continue
		}
		fields = append(fields, k)
		if slices.Contains(textFields, k) {
			bump = max(bump, Patch)
		} else {
			bump = max(bump, Minor)
		}
	}
	return fields, bump
}

var release = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)

// ParseVersion checks a release version, with or without a leading v, and
// returns it without the v.
func ParseVersion(s string) (string, error) {
	v := strings.TrimPrefix(s, "v")
	if !release.MatchString(v) {
		return "", fmt.Errorf("%q is not a release version: use MAJOR.MINOR.PATCH, like 1.2.0", s)
	}
	return v, nil
}

// NextVersion applies a bump to a release version.
func NextVersion(version string, bump Bump) (string, error) {
	v, err := ParseVersion(version)
	if err != nil {
		return "", err
	}
	var n [3]int
	for i, part := range strings.Split(v, ".") {
		if n[i], err = strconv.Atoi(part); err != nil {
			return "", err
		}
	}
	switch bump {
	case Major:
		n = [3]int{n[0] + 1, 0, 0}
	case Minor:
		n = [3]int{n[0], n[1] + 1, 0}
	case Patch:
		n[2]++
	}
	return fmt.Sprintf("%d.%d.%d", n[0], n[1], n[2]), nil
}
