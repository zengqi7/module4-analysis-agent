param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$GoArgs
)

$projectRoot = Split-Path -Parent $PSScriptRoot
$env:GOCACHE = Join-Path $projectRoot ".gocache"
$env:GOMODCACHE = Join-Path $projectRoot ".gomodcache"
$env:GOFLAGS = "-modcacherw"

New-Item -ItemType Directory -Force -Path $env:GOCACHE, $env:GOMODCACHE | Out-Null

if (-not $GoArgs -or $GoArgs.Count -eq 0) {
    Write-Host "GOCACHE=$env:GOCACHE"
    Write-Host "GOMODCACHE=$env:GOMODCACHE"
    Write-Host "GOFLAGS=$env:GOFLAGS"
    Write-Host "Usage: .\scripts\go-local.ps1 <go args>"
    exit 0
}

& go @GoArgs
exit $LASTEXITCODE
