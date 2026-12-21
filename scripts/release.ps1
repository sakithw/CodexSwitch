$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$outputDir = Join-Path $root 'dist'
New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
& "$PSScriptRoot\resources.ps1"
go build -trimpath -ldflags='-s -w -H=windowsgui' -o (Join-Path $outputDir 'CodexSwitch.exe') ./cmd/codexswitch
if ($LASTEXITCODE -ne 0) { throw "Release build failed ($LASTEXITCODE)" }
