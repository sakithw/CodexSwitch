Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    go run ./scripts/icon
    if ($LASTEXITCODE -ne 0) { throw 'Icon generation failed' }
    windres.exe -F pe-x86-64 -i assets/icon.rc -o cmd/codexswitch/icon_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw 'Resource compilation failed' }
} finally { Pop-Location }
