// Package config loads, validates, compares and bundles organisation config:
// domains, teams, members and the business problems they solve.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// SchemaVersion is the version of the config's shape. It changes only when a
// tool reading the bundle would break, and is separate from the data's version.
const SchemaVersion = 1

// DevVersion marks a bundle that was exported without a release version.
const DevVersion = "0.0.0-dev"

// The statuses an entry can have. An entry without one is active.
const (
	StatusActive     = "active"
	StatusDeprecated = "deprecated"
)

// Kinds are the collections in a config, in the order they are reported.
var Kinds = []string{"domains", "teams", "members", "problems"}

// Common holds the fields every entry has.
type Common struct {
	ID          string            `yaml:"id" json:"id"`
	Name        string            `yaml:"name,omitempty" json:"name,omitempty"`
	Description string            `yaml:"description,omitempty" json:"description,omitempty"`
	Status      string            `yaml:"status,omitempty" json:"status"`
	ReplacedBy  string            `yaml:"replaced_by,omitempty" json:"replaced_by,omitempty"`
	Links       map[string]string `yaml:"links,omitempty" json:"links,omitempty"`
}

// Domain is an area of the business.
type Domain struct {
	Common `yaml:",inline"`
}

// Team belongs to one domain.
type Team struct {
	Common `yaml:",inline"`
	Domain string `yaml:"domain" json:"domain"`
}

// Membership is a member's role in one team.
type Membership struct {
	Team string `yaml:"team" json:"team"`
	Role string `yaml:"role" json:"role"`
}

// Member is a person in one or more teams.
type Member struct {
	Common  `yaml:",inline"`
	Handles map[string]string `yaml:"handles,omitempty" json:"handles,omitempty"`
	Teams   []Membership      `yaml:"teams" json:"teams"`
}

// Problem is a business problem in one domain, worked on by any number of teams.
type Problem struct {
	Common `yaml:",inline"`
	Domain string   `yaml:"domain" json:"domain"`
	Teams  []string `yaml:"teams" json:"teams"`
}

// Config is a whole organisation's config, and the shape of a released bundle.
type Config struct {
	SchemaVersion int       `json:"schema_version"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Roles         []string  `json:"roles"`
	Domains       []Domain  `json:"domains"`
	Teams         []Team    `json:"teams"`
	Members       []Member  `json:"members"`
	Problems      []Problem `json:"problems"`
}

// ParseKind accepts a kind in the singular or plural.
func ParseKind(s string) (string, error) {
	for _, kind := range Kinds {
		if s == kind || s+"s" == kind {
			return kind, nil
		}
	}
	return "", fmt.Errorf("unknown kind %q: use one of %s", s, strings.Join(Kinds, ", "))
}

// Entries returns the entries of one kind.
func (c *Config) Entries(kind string) []any {
	switch kind {
	case "domains":
		return toAny(c.Domains)
	case "teams":
		return toAny(c.Teams)
	case "members":
		return toAny(c.Members)
	case "problems":
		return toAny(c.Problems)
	}
	return nil
}

// Common returns the shared fields of every entry of one kind, in the same
// order as Entries. The pointers refer to the config itself.
func (c *Config) Common(kind string) []*Common {
	var out []*Common
	switch kind {
	case "domains":
		for i := range c.Domains {
			out = append(out, &c.Domains[i].Common)
		}
	case "teams":
		for i := range c.Teams {
			out = append(out, &c.Teams[i].Common)
		}
	case "members":
		for i := range c.Members {
			out = append(out, &c.Members[i].Common)
		}
	case "problems":
		for i := range c.Problems {
			out = append(out, &c.Problems[i].Common)
		}
	}
	return out
}

// normalise fills in defaults and sorts everything, so that the order entries
// are written in never shows up as a change.
func (c *Config) normalise() {
	for _, kind := range Kinds {
		for _, e := range c.Common(kind) {
			if e.Status == "" {
				e.Status = StatusActive
			}
		}
	}
	for i := range c.Members {
		slices.SortFunc(c.Members[i].Teams, func(a, b Membership) int { return strings.Compare(a.Team, b.Team) })
	}
	for i := range c.Problems {
		c.Problems[i].Teams = orEmpty(c.Problems[i].Teams)
		slices.Sort(c.Problems[i].Teams)
	}
	c.Roles, c.Domains, c.Teams = orEmpty(c.Roles), orEmpty(c.Domains), orEmpty(c.Teams)
	c.Members, c.Problems = orEmpty(c.Members), orEmpty(c.Problems)
	slices.Sort(c.Roles)
	slices.SortFunc(c.Domains, func(a, b Domain) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(c.Teams, func(a, b Team) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(c.Members, func(a, b Member) int { return strings.Compare(a.ID, b.ID) })
	slices.SortFunc(c.Problems, func(a, b Problem) int { return strings.Compare(a.ID, b.ID) })
}

// ToJSON renders v as indented JSON, leaving &, < and > readable.
func ToJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err := enc.Encode(v)
	return buf.Bytes(), err
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func toAny[T any](s []T) []any {
	out := make([]any, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}
