Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    go run ./scripts/icon
    if ($LASTEXITCODE -ne 0) { throw 'Icon generation failed' }
    $v=go run ./scripts/sign version
    if($LASTEXITCODE -ne 0 -or $v -cnotmatch '^v([0-9]+)\.([0-9]+)\.([0-9]+)(-[a-zA-Z0-9.-]+)?$'){throw 'Invalid build version'}
    $parts="$($Matches[1]),$($Matches[2]),$($Matches[3]),0"
    $flags=if($Matches[4]){'2'}else{'0'}
    $rc=(Get-Content -Raw assets/icon.rc)+"`n"+(Get-Content -Raw assets/version.rc)
    $rc.Replace('BUILD_NUMBERS',$parts).Replace('BUILD_FLAGS',$flags).Replace('BUILD_VERSION',$v) | Set-Content -Encoding ascii assets/version.generated.rc
    windres.exe -F pe-x86-64 -i assets/version.generated.rc -o cmd/codexswitch/icon_windows_amd64.syso
    if ($LASTEXITCODE -ne 0) { throw 'Resource compilation failed' }
} finally { Pop-Location }
