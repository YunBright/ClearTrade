<#
.SYNOPSIS
    Generic devctl launcher — forwards any arguments to the devctl binary.

.DESCRIPTION
    Builds tools/devctl/bin/devctl.exe on first run, then forwards all
    arguments. Use this from anywhere:

        pwsh -File scripts\devctl.ps1 up
        pwsh -File scripts\devctl.ps1 logs backend -f
        pwsh -File scripts\devctl.ps1 doctor

    The first invocation may take 30-60 s to download the Go module
    dependencies; subsequent runs are instant.

.PARAMETER Args
    Arguments forwarded to the devctl binary verbatim.
#>
[CmdletBinding()]
param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Args
)

$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$binDir = Join-Path $root 'tools\devctl\bin'
$bin = Join-Path $binDir 'devctl.exe'

# Pick a PowerShell host: prefer pwsh (7+), fall back to the host that
# is running this script (handles cases where `powershell` is not on PATH
# but `$PSHOME\powershell.exe` is), and finally to `powershell` on PATH.
$psExe = $null
if (Get-Command pwsh -ErrorAction SilentlyContinue) {
    $psExe = 'pwsh'
} elseif ($PSHOME -and (Test-Path (Join-Path $PSHOME 'powershell.exe'))) {
    $psExe = (Join-Path $PSHOME 'powershell.exe')
} elseif (Get-Command powershell -ErrorAction SilentlyContinue) {
    $psExe = 'powershell'
}

# Build on first run.
if (-not (Test-Path $bin)) {
    Write-Host "[devctl] first run — building devctl (this may take a moment)..." -ForegroundColor Cyan
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw "Go is not on PATH. Install Go 1.23+ from https://go.dev/dl/ and retry."
    }
    New-Item -ItemType Directory -Force -Path $binDir | Out-Null
    Push-Location (Join-Path $root 'tools\devctl')
    try {
        go build -o $bin .
        if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
    } finally {
        Pop-Location
    }
    Write-Host "[devctl] built $bin" -ForegroundColor Green
}

& $bin -C $root @Args
exit $LASTEXITCODE
