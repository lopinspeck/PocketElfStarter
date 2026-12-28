#requires -Version 5.1
param([switch]$CheckOnly)

$ErrorActionPreference = 'Stop'

# 優先使用教材內的工具，再檢查 PATH 與 Windows 常見安裝位置。
function Find-StarterTool($Name, $LocalDir, $OtherDirs) {
    $command = Get-Command -Name $Name -CommandType Application -ErrorAction SilentlyContinue |
        Select-Object -First 1
    $paths = @((Join-Path $PSScriptRoot "$LocalDir\$Name"), $command.Source)
    foreach ($dir in $OtherDirs) {
        if ($dir) { $paths += [IO.Path]::Combine($dir, $Name) }
    }
    foreach ($path in $paths) {
        if ($path -and (Test-Path -LiteralPath $path -PathType Leaf)) { return $path }
    }
}

function Invoke-StarterBuildStep([string]$Tool, [string[]]$Arguments) {
    Write-Host "執行 $(Split-Path -Leaf $Tool) $($Arguments -join ' ')"
    & $Tool @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "上一步執行失敗（結束碼 $LASTEXITCODE）。請查看上方訊息，修正後重跑 Build.ps1。"
    }
}

$goBin = if ($env:GOROOT) { "$env:GOROOT\bin" }
$go = Find-StarterTool 'go.exe' '.tools\go\bin' @(
    $goBin, "$env:ProgramFiles\Go\bin", "$env:LOCALAPPDATA\Programs\Go\bin",
    "$env:SystemDrive\Go\bin", "$env:USERPROFILE\scoop\apps\go\current\bin"
)
$nodeDirs = @("$env:ProgramFiles\nodejs", "${env:ProgramFiles(x86)}\nodejs",
              "$env:LOCALAPPDATA\Programs\nodejs", "$env:LOCALAPPDATA\nodejs")
$node = Find-StarterTool 'node.exe' '.tools\node' $nodeDirs
$npm = Find-StarterTool 'npm.cmd' '.tools\node' $nodeDirs
$missing = @()
if (!$go) { $missing += 'Go 1.27.5 以上（go.exe，或放在 .tools\go\bin）' }
if (!$node -or !$npm) { $missing += 'Node.js 22.12 以上，含 npm（node.exe 與 npm.cmd，或放在 .tools\node）' }
if ($missing) { throw "找不到以下建置工具。請安裝後重開終端機，再執行 .\Build.ps1 -CheckOnly。`n$($missing -join "`n")" }

$oldPath, $oldToolchain, $oldGoRoot = $env:Path, $env:GOTOOLCHAIN, $env:GOROOT
$exe = Join-Path $PSScriptRoot 'PocketElfStarter.exe'
$tempExe = Join-Path $PSScriptRoot ("PocketElfStarter.{0}.exe" -f [guid]::NewGuid())
Push-Location -LiteralPath $PSScriptRoot
try {
    $env:Path = "$(Split-Path $node);$(Split-Path $go);$oldPath"
    $env:GOTOOLCHAIN = 'local'
    if ($go -eq (Join-Path $PSScriptRoot '.tools\go\bin\go.exe')) {
        $env:GOROOT = Join-Path $PSScriptRoot '.tools\go'
    }
    $goVersion = & $go version
    if ($LASTEXITCODE -ne 0 -or $goVersion -notmatch '\bgo(\d+\.\d+\.\d+)\s' -or [version]$Matches[1] -lt [version]'1.27.5') {
        throw "需要 Go 1.27.5 以上。請更新 $go（$goVersion）。"
    }
    $nodeVersion = & $node --version
    if ($LASTEXITCODE -ne 0 -or $nodeVersion -notmatch '^v(\d+\.\d+\.\d+)$' -or [version]$Matches[1] -lt [version]'22.12.0') {
        throw "需要 Node.js 22.12 以上。請更新 $node（$nodeVersion）。"
    }
    $npmVersion = & $npm --version
    if ($LASTEXITCODE -ne 0) { throw "無法執行 $npm，請檢查 Node.js 安裝。" }
    Write-Host "$goVersion　Node.js $nodeVersion　npm $npmVersion"
    if ($CheckOnly) { return }

    Push-Location -LiteralPath (Join-Path $PSScriptRoot 'frontend')
    try {
        # 只在初次建置、移除 node_modules 或更新套件鎖定檔時安裝相依套件。
        $stamp = 'node_modules\.starter-lock.sha256'
        $hash = (Get-FileHash -LiteralPath 'package-lock.json' -Algorithm SHA256).Hash
        if (!(Test-Path -LiteralPath $stamp) -or (Get-Content -LiteralPath $stamp -TotalCount 1) -ne $hash) {
            Invoke-StarterBuildStep $npm @('ci', '--no-audit', '--no-fund')
            Set-Content -LiteralPath $stamp -Value $hash -Encoding ASCII
        }
        Invoke-StarterBuildStep $npm @('run', 'build')
        Invoke-StarterBuildStep $npm @('test')
    } finally { Pop-Location }

    Invoke-StarterBuildStep $go @('test', './...')
    Invoke-StarterBuildStep $go @('build', '-tags', 'desktop,production', '-trimpath',
        '-ldflags', '-s -w -H=windowsgui', '-o', $tempExe, '.')

    # 新版成功建置後才一次替換，不先刪除原檔，也不關閉使用中的程式。
    try {
        if ([IO.File]::Exists($exe)) {
            [IO.File]::Replace($tempExe, $exe, [System.Management.Automation.Language.NullString]::Value)
        } else {
            [IO.File]::Move($tempExe, $exe)
        }
    } catch {
        throw "無法更新 PocketElfStarter.exe。請先儲存工作並關閉百寶袋小精靈，確認資料夾可寫入後再重試。$($_.Exception.Message)"
    }
    Write-Host "建置完成，請執行 $exe"
} finally {
    $env:Path, $env:GOTOOLCHAIN, $env:GOROOT = $oldPath, $oldToolchain, $oldGoRoot
    Pop-Location
    if (Test-Path -LiteralPath $tempExe -PathType Leaf) {
        Remove-Item -LiteralPath $tempExe -ErrorAction SilentlyContinue
    }
}
