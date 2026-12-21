# Exercise the real desktop windows with isolated paths, versions and user data.
$ErrorActionPreference='Stop'
$root=Split-Path -Parent $PSScriptRoot
$scratch=Join-Path $root ('.cache\portable-'+[guid]::NewGuid())
$src=Join-Path $scratch 'src'
$tools=Join-Path $scratch 'MyTools'
$downloads=Join-Path $scratch 'Downloads'
$data=Join-Path $tools 'Data'
New-Item -ItemType Directory -Path $src,$downloads,$data -Force | Out-Null
$old=Join-Path $tools 'CodexSwitch.exe'
$new=Join-Path $downloads 'CodexSwitch (1).exe'
# Copy only build inputs. Never overwrite the development executable.
foreach($folder in 'cmd','internal','scripts','assets'){
 foreach($file in Get-ChildItem -Path (Join-Path $root $folder) -Recurse -File -Include *.go,*.rc,*.txt,*.ps1){
  $to=Join-Path $src $file.FullName.Substring($root.Length+1)
  New-Item -ItemType Directory -Path (Split-Path -Parent $to) -Force | Out-Null
  Copy-Item -LiteralPath $file.FullName -Destination $to
 }
}
Copy-Item -LiteralPath (Join-Path $root 'go.mod') -Destination $src
Push-Location $src
try{
 $ver=Join-Path $src 'internal\update\version.go'
 $original=[IO.File]::ReadAllText($ver)
 foreach($v in 'v1.0.0','v1.0.1'){
  [IO.File]::WriteAllText($ver,($original -replace 'const Version = ".*"',('const Version = "'+$v+'"')))
  & .\scripts\release.ps1
  & .\scripts\verify-build.ps1 -Version $v
  [IO.File]::WriteAllText((Join-Path $src 'CHANGELOG.md'),"## $v`n`nFixture notes`n`n## Older`n")
  & .\scripts\release-assets.ps1 -Version $v
  if([IO.File]::ReadAllText((Join-Path $src 'dist\notes.md')) -ne 'Fixture notes'){throw 'Wrong notes'}
  $hash=(Get-FileHash .\dist\CodexSwitch.exe).Hash.ToLowerInvariant()
  if([IO.File]::ReadAllText((Join-Path $src 'dist\SHA256SUMS.txt')) -cne "$hash  CodexSwitch.exe`n"){throw 'Wrong checksum'}
  $dest=if($v -eq 'v1.0.0'){$old}else{$new}
  Copy-Item -LiteralPath .\dist\CodexSwitch.exe -Destination $dest
 }
}finally{Pop-Location}
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class PortableUI {
 [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr window,int id);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr window);
 [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr window);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr window,int msg,IntPtr a,IntPtr b);
}
'@
function Wait-PortableCondition([scriptblock]$condition,[string]$failure){
 for($i=0;$i -lt 300;$i++){
  if(& $condition){return}
  Start-Sleep -Milliseconds 100
 }
 throw $failure
}
function Invoke-PortableButton($process,[int]$id){
 $process.Refresh()
 $button=[PortableUI]::GetDlgItem($process.MainWindowHandle,$id)
 if(![PortableUI]::IsWindowEnabled($button) -or ![PortableUI]::IsWindowVisible($button) -or ![PortableUI]::PostMessage($button,245,0,0)){throw "Missing button $id"}
}
[IO.File]::WriteAllText((Join-Path $data 'updates.json'),'{"Disabled":true}')
[IO.File]::WriteAllText((Join-Path $data 'profiles.json'),'{"version":1,"profiles":[]}')
[IO.File]::WriteAllText((Join-Path $data 'settings.json'),'{"version":1,"theme":"dark","language":"si"}')
$savedSettings=(Get-FileHash -LiteralPath (Join-Path $data 'settings.json')).Hash
$record=Join-Path $scratch 'CodexSwitch\instance.json'
$savedLocal=$env:LOCALAPPDATA
try {
 $env:LOCALAPPDATA=$scratch
 $a=Start-Process -FilePath $old -WorkingDirectory $tools -WindowStyle Normal -PassThru
 Wait-PortableCondition {Test-Path $record} 'Old dashboard did not register'
 $b=Start-Process -FilePath $new -WorkingDirectory $downloads -WindowStyle Normal -PassThru
 Wait-PortableCondition {$b.Refresh();[PortableUI]::IsWindowVisible([PortableUI]::GetDlgItem($b.MainWindowHandle,864))} 'Existing application not detected'
 Invoke-PortableButton $b 864
 Wait-PortableCondition {![PortableUI]::IsWindowVisible([PortableUI]::GetDlgItem($b.MainWindowHandle,863))} 'Missing confirmation'
 if($a.HasExited -or (Test-Path (Join-Path $downloads 'Data'))){throw 'Side effects before confirmation'}
 Invoke-PortableButton $b 864
 Wait-PortableCondition {$a.HasExited -and ([IO.File]::ReadAllText($record).Contains('v1.0.1'))} 'No successful restart'
 if((Get-FileHash $old).Hash -ne (Get-FileHash $new).Hash -or (Test-Path (Join-Path $downloads 'Data'))){throw 'Incorrect destination'}
 if((Get-FileHash -LiteralPath (Join-Path $data 'settings.json')).Hash -ne $savedSettings){throw 'Settings changed'}
 if(Test-Path (Join-Path $tools '.CodexSwitch-update')){throw 'Staging remained'}
 'PASS: original launcher closed cooperatively, replacement initialized at the original path, release notes and checksum verified.'
}finally{
 $env:LOCALAPPDATA=$savedLocal
 foreach($process in (Get-Process -Name 'CodexSwitch','CodexSwitch (1)' -ErrorAction SilentlyContinue)){
  if($process.Path -in $old,$new){[void]$process.CloseMainWindow();if(!$process.WaitForExit(5000)){throw "Disposable window still open at $($process.Path)"}}
 }
}
