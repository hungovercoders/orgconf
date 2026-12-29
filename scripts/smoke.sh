#!/usr/bin/env bash
# Runs the whole journey with the real binary: init, commit through the git
# hook, release, change, diff. Usage: scripts/smoke.sh
set -euo pipefail
cd "$(dirname "$0")/.."

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin"
go build -o "$work/bin/" .
export PATH="$work/bin:$PATH"

fail() { echo "FAIL: $*" >&2; exit 1; }

orgconf init "$work/acme" > /dev/null
cd "$work/acme"
git init -q
git config core.hooksPath .githooks
git config user.name smoke
git config user.email smoke@example.com
git config commit.gpgsign false
git add .
git update-index --chmod=+x .githooks/pre-commit
git commit -qm "first" || fail "the hook refused a valid config"

orgconf list teams | grep -q payments_platform || fail "list"
orgconf get team payments_platform --json | grep -q '"domain": "payments"' || fail "get"
orgconf export --release 1.0.0 --out "$work/release" > /dev/null
(cd "$work/release" && sha256sum -c --quiet checksums.txt) || fail "checksums"
if orgconf diff "$work/release/orgconf.json" --next 2> /dev/null; then fail "nothing changed, yet diff gave a next version"; fi

# A bad value that is staged is refused, even when it is fixed on disk.
cp teams.yaml "$work/good.yaml"
echo '  - {id: Bad-Team, name: Bad, domain: payments}' >> teams.yaml
if orgconf validate 2> /dev/null; then fail "validate accepted Bad-Team"; fi
git add teams.yaml
cp "$work/good.yaml" teams.yaml
if git commit -qm "bad" 2> "$work/err"; then fail "the hook accepted Bad-Team"; fi
grep -q 'lower snake case' "$work/err" || fail "the hook gave no reason: $(cat "$work/err")"

echo '  - {id: checkout, name: Checkout, domain: payments}' >> teams.yaml
git commit -qam "add a team" || fail "the hook refused a valid team"
[ "$(orgconf diff "$work/release/orgconf.json" --next)" = 1.1.0 ] || fail "adding a team should be 1.1.0"
echo "smoke test passed"
