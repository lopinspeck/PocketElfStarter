#requires -Version 5.1
param([switch]$Build, [switch]$CheckOnly)

$ErrorActionPreference = 'Stop'
$exe = Join-Path $PSScriptRoot 'PocketElfStarter.exe'
$builder = Join-Path $PSScriptRoot 'Build.ps1'

if ($CheckOnly) {
    & $builder -CheckOnly
    return
}
if ($Build -or !(Test-Path -LiteralPath $exe -PathType Leaf)) {
    & $builder
}
Start-Process -FilePath $exe -WorkingDirectory $PSScriptRoot
