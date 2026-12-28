#requires -Version 5.1
# 在本專案準備 Windows x64 建置工具。使用者的系統 PATH 不會變動。
$ErrorActionPreference = 'Stop'
$tools = Join-Path $PSScriptRoot '.tools'
$null = New-Item -Type Directory -Path $tools -Force
$stage = Join-Path $tools ("install-" + [guid]::NewGuid().ToString('N'))
$null = New-Item -Type Directory -Path $stage

function Install-StarterArchive([string]$Name, [string]$Url, [string]$Digest, [string]$Folder) {
    $target = Join-Path $tools $Name
    if (Test-Path -LiteralPath $target) { throw ".tools\$Name 已有內容，請先檢查，未覆蓋。" }
    $file = Join-Path $stage "$Name.zip"
    Write-Host "正在下載 $Name 到專案的 .tools 資料夾。"
    Invoke-WebRequest -Uri $Url -OutFile $file -UseBasicParsing
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $Digest) {
        throw "$Name 檔案檢查不符，請重新下載。"
    }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory($file, $stage)
    [IO.Directory]::Move((Join-Path $stage $Folder), $target)
}

function Test-StarterVersion([string]$Name, [string]$LocalFile, [string]$Argument, [version]$Minimum) {
    $tool = Join-Path $tools $LocalFile
    if (!(Test-Path -LiteralPath $tool -PathType Leaf)) {
        $command = Get-Command -Name $Name -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
        if (!$command) { return $false }
        $tool = $command.Source
    }
    $line = & $tool $Argument
    if ($LASTEXITCODE -ne 0 -or $line -notmatch '(?:go|v)(\d+\.\d+\.\d+)') { return $false }
    return ([version]$Matches[1] -ge $Minimum)
}

$oldProtocol = [Net.ServicePointManager]::SecurityProtocol
$oldToolchain = $env:GOTOOLCHAIN
$oldProgress = $ProgressPreference
try {
    if (![Environment]::Is64BitOperatingSystem) { throw '這份教材需要 Windows x64。' }
    [Net.ServicePointManager]::SecurityProtocol = $oldProtocol -bor [Net.SecurityProtocolType]::Tls12
    $ProgressPreference = 'SilentlyContinue'
    $env:GOTOOLCHAIN = 'local'
    if (!(Test-StarterVersion 'go.exe' 'go\bin\go.exe' 'version' '1.27.5')) {
        Install-StarterArchive 'go' 'https://go.dev/dl/go1.27.5.windows-amd64.zip' 'd32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847' 'go'
    }
    if (!(Test-StarterVersion 'node.exe' 'node\node.exe' '--version' '22.12.0') -or
        (!(Test-Path -LiteralPath (Join-Path $tools 'node\npm.cmd')) -and !(Get-Command npm.cmd -ErrorAction SilentlyContinue))) {
        Install-StarterArchive 'node' 'https://nodejs.org/dist/v22.22.0/node-v22.22.0-win-x64.zip' 'c97fa376d2becdc8863fcd3ca2dd9a83a9f3468ee7ccf7a6d076ec66a645c77a' 'node-v22.22.0-win-x64'
    }
    & (Join-Path $PSScriptRoot 'Build.ps1') -CheckOnly
    Write-Host '工具已備妥，可請 Codex 重新建置並開啟程式。'
} finally {
    [Net.ServicePointManager]::SecurityProtocol = $oldProtocol
    $ProgressPreference = $oldProgress
    $env:GOTOOLCHAIN = $oldToolchain
    Remove-Item -LiteralPath $stage -Recurse -Force -ErrorAction SilentlyContinue
}
