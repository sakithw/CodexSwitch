param([Parameter(Mandatory)][string]$Version)
$ErrorActionPreference='Stop'
if($Version -cnotmatch '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\z'){throw 'Invalid stable version'}
$root=Split-Path -Parent $PSScriptRoot
$dist=Join-Path $root 'dist'
$file=Get-Item -LiteralPath (Join-Path $dist 'CodexSwitch.exe')
if($file.VersionInfo.ProductVersion -cne $Version){throw 'Version mismatch'}
$log=Get-Content -Raw -Encoding UTF8 (Join-Path $root 'CHANGELOG.md')
$section=[regex]::Matches($log,'(?ms)^## '+[regex]::Escape($Version)+'[ \t]*\r?\n(.*?)(?=^## |\z)')
if($section.Count -ne 1 -or !$section[0].Groups[1].Value.Trim()){throw 'Expected one populated changelog section for this version'}
$hash=(Get-FileHash -LiteralPath $file.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
[IO.File]::WriteAllText((Join-Path $dist 'SHA256SUMS.txt'),"$hash  CodexSwitch.exe`n")
[IO.File]::WriteAllText((Join-Path $dist 'notes.md'),$section[0].Groups[1].Value.Trim())
