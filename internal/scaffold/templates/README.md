# __ORG_NAME__ config

The versioned source for our domains, teams, members and business problems, kept with
[orgconf](https://github.com/hungovercoders/orgconf).

## Change something

1. Install the tool: `go install github.com/hungovercoders/orgconf@__ORGCONF_VERSION__`
2. Turn on the git hook, once per clone: `git config core.hooksPath .githooks`
3. Edit the YAML files, then run `orgconf validate`.

IDs, references, roles and statuses are lower snake case. An ID is what other tools rely on, so
deprecate an entry (`status: deprecated`, with `replaced_by` if something took over) before removing it.

## Release it

Run the **Release** workflow from the Actions tab. It works out the next version from what changed.

## Read it from another tool

Download `orgconf.json` from a pinned release:

```bash
gh release download v1.0.0 --repo OWNER/REPO --pattern orgconf.json
```
