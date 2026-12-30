# Operator acceptance checks

These checks exercise the primary operator workflow against an isolated temporary workspace. They do not replace the automated test suite or a review of the target host's access controls.

Run them with a freshly built or downloaded SEM binary. Do not point the test workspace at an existing evidence workspace.

## Linux

```sh
set -eu
export SCARYNET_HOME="$(mktemp -d)/sem-acceptance"
SEM="./sem" # change to the path of the downloaded binary if needed

"$SEM" version
"$SEM" init

case_output="$("$SEM" case create --title "SEM acceptance test" --notes "Temporary test data")"
printf '%s\n' "$case_output"
case_id="$(printf '%s\n' "$case_output" | sed -n 's/^ID: //p')"
test -n "$case_id"

printf 'ScaryNet SEM acceptance evidence\n' > ./sem-acceptance-evidence.txt
import_output="$("$SEM" evidence add --case "$case_id" ./sem-acceptance-evidence.txt)"
printf '%s\n' "$import_output"
evidence_id="$(printf '%s\n' "$import_output" | sed -n 's/^ID: //p')"
test -n "$evidence_id"

"$SEM" case list
"$SEM" evidence list --case "$case_id"
"$SEM" evidence verify "$evidence_id"
"$SEM" custody record --evidence "$evidence_id" --action transferred --note "Acceptance test hand-off"
"$SEM" audit list
"$SEM" audit
"$SEM" storage check

# Export must create a verified copy and must refuse to overwrite it.
"$SEM" evidence export "$evidence_id" ./sem-acceptance-export.txt
cmp ./sem-acceptance-evidence.txt ./sem-acceptance-export.txt
if "$SEM" evidence export "$evidence_id" ./sem-acceptance-export.txt; then
  echo "ERROR: export unexpectedly overwrote an existing file" >&2
  exit 1
fi

echo "Acceptance checks passed. Workspace: $SCARYNET_HOME"
```

## Windows PowerShell

```powershell
$ErrorActionPreference = "Stop"
$env:SCARYNET_HOME = Join-Path $env:TEMP ("sem-acceptance-" + [guid]::NewGuid())
$Sem = (Resolve-Path ".\sem.exe").Path # adjust if the binary is elsewhere

& $Sem version
& $Sem init

$caseOutput = & $Sem case create --title "SEM acceptance test" --notes "Temporary test data"
$caseOutput
$caseId = [regex]::Match(($caseOutput -join "`n"), '(?m)^ID: (\S+)$').Groups[1].Value
if (-not $caseId) { throw "Could not read case ID" }

$source = Join-Path $PWD "sem-acceptance-evidence.txt"
$destination = Join-Path $PWD "sem-acceptance-export.txt"
Set-Content -Path $source -Value "ScaryNet SEM acceptance evidence" -NoNewline

$importOutput = & $Sem evidence add --case $caseId $source
$importOutput
$evidenceId = [regex]::Match(($importOutput -join "`n"), '(?m)^ID: (\S+)$').Groups[1].Value
if (-not $evidenceId) { throw "Could not read evidence ID" }

& $Sem case list
& $Sem evidence list --case $caseId
& $Sem evidence verify $evidenceId
& $Sem custody record --evidence $evidenceId --action transferred --note "Acceptance test hand-off"
& $Sem audit list
& $Sem audit
& $Sem storage check
& $Sem evidence export $evidenceId $destination

if ((Get-FileHash $source -Algorithm SHA256).Hash -ne (Get-FileHash $destination -Algorithm SHA256).Hash) {
    throw "Exported evidence digest does not match the source"
}

# A second export to the same destination must fail without changing it.
$before = (Get-FileHash $destination -Algorithm SHA256).Hash
& $Sem evidence export $evidenceId $destination
if ($LASTEXITCODE -eq 0) { throw "Export unexpectedly overwrote an existing file" }
$after = (Get-FileHash $destination -Algorithm SHA256).Hash
if ($before -ne $after) { throw "Existing export destination changed" }

Write-Host "Acceptance checks passed. Workspace: $env:SCARYNET_HOME"
```

## Expected result

- Initialization succeeds in the isolated workspace.
- Case and evidence IDs are printed and can be used by subsequent commands.
- Evidence verification reports `PASS`.
- Audit verification reports `PASS` and includes the case, import, custody, and export events.
- Storage check reports no corrupt or missing objects and no staging files requiring review.
- Exported bytes match the source; a second export to the same path fails and leaves the existing file unchanged.

## Cleanup

The workspace and two sample files are test data. After reviewing the output, remove only the temporary paths created for this test. Never use cleanup commands against a real evidence workspace. On Windows, inspect the inherited ACL on the workspace parent; SEM does not rewrite Windows ACLs.
