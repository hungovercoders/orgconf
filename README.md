# orgconf

A small CLI that keeps an organisation's **domains, teams, members and business problems** in YAML,
checks them, and releases them as a versioned JSON bundle for other tools to read.

This repo is the tool. Your data lives in your own config repo, which `orgconf init` creates.

## Install

Download it for Linux, macOS or Windows from [Releases](https://github.com/hungovercoders/orgconf/releases),
or with Go:

```bash
go install github.com/hungovercoders/orgconf@latest
```

## Look things up

Make a released config your default, once. You then get its latest release from any directory:

```bash
orgconf use github:acme/acme_config
orgconf list teams --domain payments
orgconf list members --team payments_platform
orgconf get problem failed_card_payments
```

Add `@v1.2.0` to stay on one version. For a private repo, log in with `gh auth login` or set `GH_TOKEN`.
Offline, you get the last release you read, with a warning.

`list` and `get` read the first of these they find, and say which on stderr:

1. `--source`: a directory, an `orgconf.json`, or `github:OWNER/REPO[@VERSION]`
2. The `ORGCONF_SOURCE` environment variable, in the same forms
3. The current directory, if it is a config repo
4. The default set by `orgconf use`

## Create a config repo

```bash
orgconf init acme_config --repo acme/acme_config
cd acme_config
git init
git config core.hooksPath .githooks   # once per clone
orgconf validate
```

You get five YAML files with examples, a pre-commit hook, a CI workflow and a release workflow. The hook
and CI run the same `orgconf validate`.

| Command | What it does |
| --- | --- |
| `orgconf init [directory]` | Create a config repo. Never overwrites a file. |
| `orgconf use [source]` | Set, show or `--unset` your default config. |
| `orgconf validate` | Check fields, lower snake case and references. |
| `orgconf list <kind>` | List domains, teams, members or problems. Filter with `--domain` and `--team`; `--json` for whole entries. |
| `orgconf get <kind> <id>` | Show one entry. `--json` for JSON. |
| `orgconf export` | Print the bundle, or write the release files with `--release 1.2.0 --out dist`. |
| `orgconf diff <old> [new]` | Show what changed and the version bump it needs. `--next` prints the next version. |

`validate`, `export` and `diff` work on the config you are editing, so they read the current directory and
ignore your default.

## The files

| File | Holds | Fields of its own |
| --- | --- | --- |
| `orgconf.yaml` | Settings | `schema_version`, `name`, and the `roles` you allow |
| `domains.yaml` | Areas of the business | |
| `teams.yaml` | Teams, each in one domain | `domain` |
| `members.yaml` | People, each in one or more teams | `teams` (a `team` and `role` each), `handles` |
| `problems.yaml` | Business problems, each in one domain | `domain`, `teams` |

Every entry also has an `id` and a `name` (optional for members), and can have a `description`, `links`,
`status` (`active` by default, or `deprecated`) and `replaced_by`.

**Lower snake case** is required for IDs, references, roles, statuses, the organisation's name, and the
keys of `links` and `handles`. Only names, descriptions, URLs and handles themselves are free text.

**Personal data:** a public release is hard to take back. There is no email field, handles that look like
email addresses are refused, and a member's name is optional.

## Versions

Your data has a semantic version, worked out from what changed:

| Bump | When |
| --- | --- |
| major | An ID, a role or the organisation's name was removed or renamed |
| minor | Something was added, deprecated, or now relates to something else |
| patch | Only names, descriptions, links or handles changed |

Deprecate an entry before you remove it, so tools that use its ID have time to move.

`schema_version` is separate. It is the version of the bundle's shape, and changes only when tools that
read the bundle would break.

## Read a release from another tool

Run the **Release** workflow in your config repo. Each release has `orgconf.json`, its JSON Schema
(`orgconf.schema.json`) and `checksums.txt`. Pin a version, so that a
major release can't break the tool without warning:

```bash
gh release download v1.0.0 --repo OWNER/REPO --pattern orgconf.json
jq -r '.teams[] | select(.domain == "payments") | .id' orgconf.json
```

## Work on orgconf

```bash
git config core.hooksPath .githooks
go test ./...
scripts/smoke.sh   # init, hook, export and diff with the real binary
```

Push a `v*` tag to release the tool. A new field goes in the Go types and `orgconf.schema.json`; a test
fails if they disagree.

## Licence

[MIT](LICENSE)
