package config

import (
	"fmt"
	"slices"
)

// Filter returns a config holding only the entries of one kind that belong to
// a domain, a team, or both. An empty filter matches everything.
func (c *Config) Filter(kind, domain, team string) (*Config, error) {
	if domain == "" && team == "" {
		return c, nil
	}
	if domain != "" && kind == "domains" {
		return nil, fmt.Errorf("--domain filters teams, members or problems, not %s", kind)
	}
	if team != "" && kind != "members" && kind != "problems" {
		return nil, fmt.Errorf("--team filters members or problems, not %s", kind)
	}
	for _, f := range []struct{ kind, id string }{{"domains", domain}, {"teams", team}} {
		if f.id != "" && !slices.ContainsFunc(c.Common(f.kind), func(e *Common) bool { return e.ID == f.id }) {
			return nil, fmt.Errorf("%q is not in %s", f.id, f.kind)
		}
	}

	domainOf := map[string]string{}
	for _, t := range c.Teams {
		domainOf[t.ID] = t.Domain
	}
	out := &Config{}
	for _, t := range c.Teams {
		if t.Domain == domain {
			out.Teams = append(out.Teams, t)
		}
	}
	for _, m := range c.Members {
		inDomain := func(t Membership) bool { return domainOf[t.Team] == domain }
		inTeam := func(t Membership) bool { return t.Team == team }
		if (domain == "" || slices.ContainsFunc(m.Teams, inDomain)) && (team == "" || slices.ContainsFunc(m.Teams, inTeam)) {
			out.Members = append(out.Members, m)
		}
	}
	for _, p := range c.Problems {
		if (domain == "" || p.Domain == domain) && (team == "" || slices.Contains(p.Teams, team)) {
			out.Problems = append(out.Problems, p)
		}
	}
	return out, nil
}
