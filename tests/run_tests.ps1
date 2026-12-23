# Runs every test of tigr_proxy from the repository root. Needs tigr_url and tigr_http
# (sibling checkouts by default, or folders passed with -UrlPath and -HttpPath).
# tigr_http 0.2.0 does not pass --strict, so the tests run without it.
param([string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$UrlPath = '', [string]$HttpPath = '', [string]$NetPath = '')
Set-Location (Join-Path $PSScriptRoot '..')
$parent = Split-Path -Parent (Get-Location).Path
if ($UrlPath -eq '') { $UrlPath = Join-Path $parent 'tigr_url' }
if ($HttpPath -eq '') { $HttpPath = Join-Path $parent 'tigr_http' }
if ($NetPath -eq '') { $NetPath = Join-Path $parent 'tigr_net' }
& $Daomai run --path . --path $UrlPath --path $HttpPath --path $NetPath tests/proxy_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED proxy_probe'; exit 1 }
& $Daomai run --path . --path $UrlPath --path $HttpPath --path $NetPath tests/relay_growth_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED relay_growth_probe'; exit 1 }
# Offline part of tests/singbox; the comparison with sing-box is run by hand (tests/singbox/README.md).
& $Daomai run --path tests/singbox tests/singbox/features_probe.tg
if ($LASTEXITCODE -ne 0) { Write-Host 'FAILED features_probe'; exit 1 }
Write-Host 'all tigr_proxy tests passed'
