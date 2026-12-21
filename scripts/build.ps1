$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$outputDir = Join-Path $root 'dist'
New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
go build -o (Join-Path $outputDir 'CodexSwitch.exe') ./cmd/codexswitch
