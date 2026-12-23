param(
    # Sibling checkouts by default, as in tests/run_tests.ps1; tigr_proxy is this checkout.
    [string]$Daomai = $(if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }), [string]$UrlPath = '', [string]$HttpPath = '', [string]$NetPath = ''
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$parent = Split-Path -Parent $root
if ($UrlPath -eq '') { $UrlPath = Join-Path $parent 'tigr_url' }
if ($HttpPath -eq '') { $HttpPath = Join-Path $parent 'tigr_http' }
if ($NetPath -eq '') { $NetPath = Join-Path $parent 'tigr_net' }
foreach ($folder in $UrlPath, $HttpPath, $NetPath) {
    if (-not (Test-Path $folder)) { throw "missing module: $folder" }
}
$deps = Join-Path $PSScriptRoot 'work/linux-deps'
New-Item -ItemType Directory -Force $deps | Out-Null
# tigr_net selects its Windows system layer unless the build overrides it.
Set-Content -LiteralPath (Join-Path $deps 'tigr_net_sys.tg') -Value 'from tigr_net.linux.sys import *' -Encoding ascii
& $Daomai build (Join-Path $PSScriptRoot 'check.tg') --target linux-x64 --path $deps --path $PSScriptRoot --path $root --path $UrlPath --path $HttpPath --path $NetPath -o (Join-Path $PSScriptRoot 'work/check')
if ($LASTEXITCODE -ne 0) { throw 'build failed' }
