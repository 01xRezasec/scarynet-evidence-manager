param([Parameter(Mandatory = $true)][string]$SemPath)
$ErrorActionPreference = "Stop"
$Sem = (Resolve-Path $SemPath).Path
if (-not (Test-Path -LiteralPath $Sem -PathType Leaf)) { throw "SEM binary not found: $Sem" }
function Invoke-Sem {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    $output = & $script:Sem @Arguments
    if ($LASTEXITCODE -ne 0) { throw "SEM command failed ($LASTEXITCODE): sem $($Arguments -join ' ')" }
    return $output
}
$tempRoot = Join-Path ([IO.Path]::GetTempPath()) ("sem-acceptance-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tempRoot | Out-Null
$env:SCARYNET_HOME = Join-Path $tempRoot "workspace"
try {
    Push-Location $tempRoot
    try {
        Invoke-Sem version | Out-Host
        Invoke-Sem init | Out-Host
        $caseOutput = Invoke-Sem case create --title "SEM operator acceptance" --notes "Temporary acceptance data"
        $caseOutput | Out-Host
        $caseId = [regex]::Match(($caseOutput -join [Environment]::NewLine), '(?m)^ID: (\S+)$').Groups[1].Value
        if (-not $caseId) { throw "Could not read case ID" }
        $source = Join-Path $tempRoot "evidence.txt"
        $destination = Join-Path $tempRoot "exported.txt"
        [IO.File]::WriteAllText($source, "ScaryNet SEM operator acceptance evidence" + [Environment]::NewLine, [Text.UTF8Encoding]::new($false))
        $importOutput = Invoke-Sem evidence add --case $caseId $source
        $importOutput | Out-Host
        $evidenceId = [regex]::Match(($importOutput -join [Environment]::NewLine), '(?m)^ID: (\S+)$').Groups[1].Value
        if (-not $evidenceId) { throw "Could not read evidence ID" }
        Invoke-Sem case list | Out-Host
        Invoke-Sem evidence list --case $caseId | Out-Host
        $verify = Invoke-Sem evidence verify $evidenceId
        if (($verify -join [Environment]::NewLine) -notmatch '(?m)^PASS:') { throw "Evidence verification did not report PASS" }
        Invoke-Sem custody record --evidence $evidenceId --action transferred --note "Acceptance hand-off" | Out-Host
        $auditList = Invoke-Sem audit list
        if (($auditList -join [Environment]::NewLine) -notmatch 'custody.recorded') { throw "Custody event missing from audit list" }
        $audit = Invoke-Sem audit
        if (($audit -join [Environment]::NewLine) -notmatch '(?m)^PASS: verified') { throw "Audit verification did not report PASS" }
        $storage = Invoke-Sem storage check
        $storage | Out-Host
        if (($storage -join [Environment]::NewLine) -notmatch 'Corrupt objects or path mismatches: 0') { throw "Storage check found corrupt objects" }
        if (($storage -join [Environment]::NewLine) -notmatch 'Missing referenced objects: 0') { throw "Storage check found missing objects" }
        Invoke-Sem evidence export $evidenceId $destination | Out-Host
        $sourceHash = (Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash
        $exportHash = (Get-FileHash -LiteralPath $destination -Algorithm SHA256).Hash
        if ($sourceHash -ne $exportHash) { throw "Exported evidence digest does not match source" }
        $before = (Get-FileHash -LiteralPath $destination -Algorithm SHA256).Hash
        & $Sem evidence export $evidenceId $destination
        $overwriteExit = $LASTEXITCODE
        if ($overwriteExit -eq 0) { throw "Export unexpectedly overwrote an existing file" }
        $after = (Get-FileHash -LiteralPath $destination -Algorithm SHA256).Hash
        if ($before -ne $after) { throw "Existing export destination changed after rejected overwrite" }
        Write-Host "Operator acceptance passed."
    } finally { Pop-Location }
} finally {
    Remove-Item -LiteralPath $tempRoot -Recurse -Force
    Remove-Item Env:SCARYNET_HOME -ErrorAction SilentlyContinue
}
