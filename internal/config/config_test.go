package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var valid = map[string]string{
	"orgconf.yaml": "schema_version: 1\nname: acme\nroles: [lead, engineer]\n",
	"domains.yaml": "domains:\n  - {id: payments, name: Payments, links: {docs: 'https://example.com'}}\n  - {id: billing, name: Billing, status: deprecated, replaced_by: payments}\n",
	"teams.yaml":   "teams:\n  - {id: platform, name: Platform, domain: payments}\n  - {id: checkout, name: Checkout, domain: payments}\n",
	"members.yaml": "members:\n  - id: ada\n    handles: {github: ada-l}\n    teams:\n      - {team: platform, role: lead}\n      - {team: checkout, role: engineer}\n",
	"problems.yaml": "problems:\n  - {id: declined_cards, name: Declined & lost cards, domain: payments, teams: [platform, checkout]}\n" +
		"  - {id: unowned, name: Unowned, domain: payments}\n",
}

// write makes a valid config, then replaces old with new in one file.
func write(t *testing.T, file, old, new string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range valid {
		if name == file {
			if !strings.Contains(content, old) {
				t.Fatalf("%s does not contain %q", file, old)
			}
			content = strings.Replace(content, old, new, 1)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func load(t *testing.T, source string) *Config {
	t.Helper()
	c, err := Load(source)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSnakeCase(t *testing.T) {
	for _, s := range []string{"a", "payments", "payments_platform", "team_2", "a1_b2"} {
		if !IsSnakeCase(s) {
			t.Errorf("%q should be allowed", s)
		}
	}
	for _, s := range []string{"", "Payments", "payments-platform", "payments platform", "_a", "a_", "a__b", "2fast", "café", "a\n"} {
		if IsSnakeCase(s) {
			t.Errorf("%q should be refused", s)
		}
	}
}

func TestValidation(t *testing.T) {
	tests := []struct{ name, file, old, new, want string }{
		{"id case", "teams.yaml", "id: platform", "id: Platform-Team", `teams.yaml:2: teams[0].id: "Platform-Team" must be lower snake case`},
		{"org name", "orgconf.yaml", "acme", "Acme", `orgconf.yaml:2: name: "Acme" must be lower snake case`},
		{"role case", "orgconf.yaml", "engineer", "Engineer", `roles[1]: "Engineer" must be lower snake case`},
		{"reference case", "teams.yaml", "domain: payments", "domain: Payments", `teams[0].domain: "Payments" must be lower snake case`},
		{"link key", "domains.yaml", "docs:", "Docs:", `domains[0].links.Docs: "Docs" must be lower snake case`},
		{"handle key", "members.yaml", "github:", "GitHub:", `members[0].handles.GitHub: "GitHub" must be lower snake case`},
		{"status", "domains.yaml", "status: deprecated", "status: retired", `domains[1].status: "retired" must be active or deprecated`},
		{"missing id", "teams.yaml", "id: platform, ", "", "teams.yaml:2: teams[0].id: is required"},
		{"missing name", "teams.yaml", "name: Platform, ", "", "teams[0].name: is required"},
		{"duplicate id", "teams.yaml", "id: checkout", "id: platform", `teams.yaml:3: teams[1].id: "platform" is already used in teams`},
		{"unknown domain", "teams.yaml", "domain: payments", "domain: nope", `teams[0].domain: "nope" is not in domains`},
		{"unknown team", "members.yaml", "team: platform", "team: nope", `members.yaml:5: members[0].teams[0].team: "nope" is not in teams`},
		{"unknown role", "members.yaml", "role: lead", "role: boss", `"boss" is not in roles`},
		{"no team", "members.yaml", "teams:\n      - {team: platform, role: lead}\n      - {team: checkout, role: engineer}", "teams: []", "needs at least one team"},
		{"same team twice", "members.yaml", "team: checkout", "team: platform", `"platform" is listed twice`},
		{"problem team", "problems.yaml", "[platform, checkout]", "[platform, platform]", `problems[0].teams[1]: "platform" is listed twice`},
		{"email handle", "members.yaml", "ada-l", "ada@example.com", "must not be an email address"},
		{"bad url", "domains.yaml", "https://example.com", "example.com", "must be an http or https URL"},
		{"replaced by unknown", "domains.yaml", "replaced_by: payments", "replaced_by: nope", `"nope" is not in domains`},
		{"replaced by itself", "domains.yaml", "replaced_by: payments", "replaced_by: billing", `"billing" is deprecated itself`},
		{"replaced while active", "domains.yaml", "status: deprecated, ", "", "is only for an entry whose status is deprecated"},
		{"unknown field", "teams.yaml", "domain: payments", "domain: payments, colour: red", `teams.yaml:2: unknown field "colour"`},
		{"wrong type", "teams.yaml", "domain: payments", "domain: [payments]", "teams.yaml:2: cannot unmarshal"},
		{"bad yaml", "teams.yaml", "teams:", "teams: [", "teams.yaml"},
		{"two documents", "teams.yaml", "teams:", "---\nteams: []\n---\nteams:", "single YAML document"},
		{"schema version", "orgconf.yaml", "schema_version: 1", "schema_version: 2", "reads 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(write(t, tt.file, tt.old, tt.new))
			var issues Issues
			if !errors.As(err, &issues) {
				t.Fatalf("got %v, want issues", err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got:\n%v\nwant it to contain:\n%s", err, tt.want)
			}
		})
	}
}

func TestMissingFiles(t *testing.T) {
	if _, err := Load(t.TempDir()); err == nil || !strings.Contains(err.Error(), "orgconf init") {
		t.Errorf("got %v", err)
	}
	dir := write(t, "", "", "")
	if err := os.Remove(filepath.Join(dir, "teams.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "teams.yaml: file is missing") {
		t.Errorf("got %v", err)
	}
}

func TestEmptyCollections(t *testing.T) {
	dir := t.TempDir()
	for name := range valid {
		content := "# nothing yet\n"
		if name == SettingsFile {
			content = "schema_version: 1\nname: acme\n"
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := ToJSON(load(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("null")) {
		t.Errorf("empty collections must be [], got:\n%s", data)
	}
}

func TestExportRoundTripsAndMatchesSchema(t *testing.T) {
	c := load(t, write(t, "", "", ""))
	c.Version = "1.2.3"
	out := t.TempDir()
	if err := Export(c, out); err != nil {
		t.Fatal(err)
	}
	if again := load(t, filepath.Join(out, BundleFile)); !reflect.DeepEqual(c, again) {
		t.Errorf("bundle reads back as %+v, want %+v", again, c)
	}
	data, err := os.ReadFile(filepath.Join(out, BundleFile))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("Declined & lost")) {
		t.Error("text should not be HTML-escaped")
	}

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Schema))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("orgconf.schema.json", doc); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile("orgconf.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	check := func(data []byte) error {
		v, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return schema.Validate(v)
	}
	if err := check(data); err != nil {
		t.Errorf("bundle does not match its schema: %v", err)
	}
	if check(bytes.Replace(data, []byte(`"id": "platform"`), []byte(`"id": "Platform"`), 1)) == nil {
		t.Error("the schema should refuse an id that is not snake case")
	}
}

// Every field the Go types can write must be in the schema, and the reverse.
func TestSchemaCoversEveryField(t *testing.T) {
	var schema struct {
		Properties map[string]any
		Defs       map[string]struct{ Properties map[string]any } `json:"$defs"`
	}
	if err := json.Unmarshal(Schema, &schema); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		value any
		props map[string]any
	}{
		"bundle":  {Config{}, schema.Properties},
		"domain":  {Domain{}, schema.Defs["domain"].Properties},
		"team":    {Team{}, schema.Defs["team"].Properties},
		"member":  {Member{}, schema.Defs["member"].Properties},
		"problem": {Problem{}, schema.Defs["problem"].Properties},
	} {
		fields := map[string]bool{}
		for _, f := range reflect.VisibleFields(reflect.TypeOf(tt.value)) {
			if !f.Anonymous {
				fields[strings.Split(f.Tag.Get("json"), ",")[0]] = true
			}
		}
		for f := range fields {
			if tt.props[f] == nil {
				t.Errorf("%s: %s is not in the schema", name, f)
			}
		}
		for f := range tt.props {
			if !fields[f] {
				t.Errorf("%s: the schema has %s, the Go type does not", name, f)
			}
		}
	}
}

func TestDiff(t *testing.T) {
	tests := []struct {
		name, file, old, new string
		want                 Bump
	}{
		{"nothing", "", "", "", None},
		{"reordered", "problems.yaml", "[platform, checkout]", "[checkout, platform]", None},
		{"explicit default", "teams.yaml", "domain: payments", "domain: payments, status: active", None},
		{"label", "teams.yaml", "name: Platform", "name: The Platform", Patch},
		{"handle", "members.yaml", "ada-l", "ada-lovelace", Patch},
		{"moved", "teams.yaml", "domain: payments", "domain: billing", Minor},
		{"deprecated", "teams.yaml", "domain: payments", "domain: payments, status: deprecated", Minor},
		{"added", "domains.yaml", "domains:", "domains:\n  - {id: growth, name: Growth}", Minor},
		{"role added", "orgconf.yaml", "engineer", "engineer, designer", Minor},
		{"removed", "problems.yaml", "  - {id: unowned, name: Unowned, domain: payments}\n", "", Major},
		{"renamed id", "problems.yaml", "id: unowned", "id: orphaned", Major},
		{"org renamed", "orgconf.yaml", "acme", "acme_corp", Major},
	}
	from := load(t, write(t, "", "", ""))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changes, bump, err := Diff(from, load(t, write(t, tt.file, tt.old, tt.new)))
			if err != nil {
				t.Fatal(err)
			}
			if bump != tt.want {
				t.Errorf("got %s, want %s: %v", bump, tt.want, changes)
			}
		})
	}
}

func TestNextVersion(t *testing.T) {
	for _, tt := range []struct {
		from string
		bump Bump
		want string
	}{{"1.2.3", Patch, "1.2.4"}, {"v1.2.3", Minor, "1.3.0"}, {"1.2.3", Major, "2.0.0"}} {
		if got, err := NextVersion(tt.from, tt.bump); err != nil || got != tt.want {
			t.Errorf("%s + %s = %s, %v; want %s", tt.from, tt.bump, got, err, tt.want)
		}
	}
	for _, bad := range []string{DevVersion, "1.2", "01.2.3", "latest"} {
		if _, err := NextVersion(bad, Patch); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func TestFilter(t *testing.T) {
	c := load(t, write(t, "teams.yaml", "name: Checkout, domain: payments", "name: Checkout, domain: billing"))
	for _, tt := range []struct{ kind, domain, team, want string }{
		{"teams", "", "", "checkout platform"},
		{"teams", "payments", "", "platform"},
		{"members", "", "platform", "ada"},
		{"members", "billing", "", "ada"},
		{"problems", "payments", "", "declined_cards unowned"},
		{"problems", "payments", "checkout", "declined_cards"},
		{"problems", "billing", "", ""},
	} {
		got, err := c.Filter(tt.kind, tt.domain, tt.team)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, e := range got.Common(tt.kind) {
			ids = append(ids, e.ID)
		}
		if strings.Join(ids, " ") != tt.want {
			t.Errorf("%+v gave %v", tt, ids)
		}
	}
	for _, tt := range []struct{ kind, domain, team string }{
		{"domains", "payments", ""}, {"teams", "", "platform"}, {"teams", "nope", ""}, {"members", "", "nope"},
	} {
		if _, err := c.Filter(tt.kind, tt.domain, tt.team); err == nil {
			t.Errorf("%+v should be refused", tt)
		}
	}
}
