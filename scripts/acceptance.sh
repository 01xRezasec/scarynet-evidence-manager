#!/usr/bin/env bash
set -euo pipefail
if [[ $# -ne 1 ]]; then echo "Usage: $0 /path/to/sem" >&2; exit 2; fi
sem="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
if [[ ! -x "$sem" ]]; then echo "SEM binary is not executable: $sem" >&2; exit 2; fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
export SCARYNET_HOME="$tmp/workspace"
cd "$tmp"
"$sem" version
"$sem" init
case_output="$("$sem" case create --title "SEM operator acceptance" --notes "Temporary acceptance data")"
printf '%s\n' "$case_output"
case_id="$(printf '%s\n' "$case_output" | sed -n 's/^ID: //p')"
test -n "$case_id"
printf 'ScaryNet SEM operator acceptance evidence\n' > evidence.txt
import_output="$("$sem" evidence add --case "$case_id" evidence.txt)"
printf '%s\n' "$import_output"
evidence_id="$(printf '%s\n' "$import_output" | sed -n 's/^ID: //p')"
test -n "$evidence_id"
"$sem" case list
"$sem" evidence list --case "$case_id"
"$sem" evidence verify "$evidence_id" | grep -q '^PASS:'
"$sem" custody record --evidence "$evidence_id" --action transferred --note "Acceptance hand-off"
"$sem" audit list | grep -q 'custody.recorded'
"$sem" audit | grep -q '^PASS: verified'
"$sem" storage check | tee storage-check.txt
grep -q 'Corrupt objects or path mismatches: 0' storage-check.txt
grep -q 'Missing referenced objects: 0' storage-check.txt
"$sem" evidence export "$evidence_id" exported.txt
cmp evidence.txt exported.txt
before="$(sha256sum exported.txt | cut -d ' ' -f 1)"
if "$sem" evidence export "$evidence_id" exported.txt; then echo "ERROR: export unexpectedly overwrote an existing file" >&2; exit 1; fi
after="$(sha256sum exported.txt | cut -d ' ' -f 1)"
test "$before" = "$after"
echo "Operator acceptance passed."
