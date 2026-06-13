<#
.SYNOPSIS
    One-click local dev startup. Equivalent to `devctl up`.

.DESCRIPTION
    Brings up Postgres + Redis (via docker compose), builds and starts
    the Go backend natively (with hot-reload on file save), and starts
    the Angular dev server (ng serve). Press Ctrl+C to stop.

    This script is a thin wrapper around scripts\devctl.ps1 — use that
    for any other subcommand (logs, status, doctor, etc).
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$wrapper = Join-Path $PSScriptRoot 'devctl.ps1'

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
} else {
    throw "No PowerShell host found. Install PowerShell 7+ (pwsh) or use Windows PowerShell 5.1+."
}

& $psExe -NoProfile -File $wrapper up
exit $LASTEXITCODE
