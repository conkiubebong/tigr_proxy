# Runs every test of tigr-proxy from the repository root. Needs tigr-url and tigr-http
# (daomai install tigr-url tigr-http, or checkouts passed with -UrlPath and -HttpPath).
# tigr-http 0.2.0 does not pass --strict, so the tests run without it.
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$UrlPath = 'modules', [string]$HttpPath = 'modules')
Set-Location (Join-Path $PSScriptRoot '..')
& $Daomai run --path . --path $UrlPath --path $HttpPath tests/proxy_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED proxy_probe'; exit 1 }
Write-Host 'all tigr-proxy tests passed'
