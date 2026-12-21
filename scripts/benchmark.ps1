param([switch]$CheckUpdates,[switch]$Tray,[int]$Projects=0, [int[]]$Counts = @(20,100,1000), [int]$Seconds = 60)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class Metrics {
 [DllImport("user32.dll")] public static extern int GetMenuItemCount(IntPtr menu);
 [DllImport("user32.dll",EntryPoint="SendMessageW")] public static extern IntPtr SendMessagePtr(IntPtr window,int msg,IntPtr w,IntPtr l);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr window,int msg,IntPtr w,IntPtr l);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr FindWindow(string cls,string title);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern int GetGuiResources(IntPtr process,int flag);
 [DllImport("user32.dll")] public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr value);
 [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr window,int id);
 [DllImport("user32.dll")] public static extern int SendMessage(IntPtr window,int msg,int w,int l);
 [DllImport("user32.dll")] public static extern bool PrintWindow(IntPtr hwnd,IntPtr hdc,int flags);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr hwnd,out Rect rect);
 public struct Rect { public int left,top,right,bottom; }
 [DllImport("psapi.dll")] static extern bool QueryWorkingSet(IntPtr process, [Out] ulong[] info,int bytes);
 public static long PrivateWS(IntPtr process) {
   var pages = new ulong[65536];
   if(!QueryWorkingSet(process,pages,pages.Length*8)) return -1;
   long count=0;
   for(ulong i=1;i<=pages[0];i++) if((pages[i]&256)==0) count++;
   return count*Environment.SystemPageSize;
 }
}
'@
# Opens the notification menu and waits for the native popup window.
function Open-TrayMenu {
 [void][Metrics]::PostMessage($hwnd,0x8010,[IntPtr]1,[IntPtr]0x205)
 for($i=0;$i -lt 100;$i++){
  $menu=[Metrics]::FindWindow('#32768',$null)
  if($menu -ne [IntPtr]::Zero -and [Metrics]::IsWindowVisible($menu)){ return $menu }
  Start-Sleep -Milliseconds 20
 }
 throw 'Tray menu did not open'
}
# Exit completely is the last item. Select it by position, because arrow keys are
# relative to whatever item the real mouse pointer happens to hover.
function Select-TrayExit {
 $popup=[Metrics]::FindWindow('#32768',$null)
 $items=[Metrics]::GetMenuItemCount([Metrics]::SendMessagePtr($popup,0x1E1,[IntPtr]::Zero,[IntPtr]::Zero))
 [void][Metrics]::SendMessage($popup,0x1E5,$items-1,0)
 [void][Metrics]::PostMessage($hwnd,0x100,[IntPtr]0x0D,[IntPtr]::Zero)
}
foreach ($count in $Counts) {
 $dir = Join-Path $root ('.cache\bench-' + [guid]::NewGuid())
 $data = Join-Path $dir Data
 New-Item -ItemType Directory -Path $data -Force | Out-Null
 $exe = Join-Path $dir 'CodexSwitch.exe'
 Copy-Item -LiteralPath (Join-Path $root 'dist\CodexSwitch.exe') -Destination $exe
 $items = @(foreach ($i in 1..$count) {
  @{id=[guid]::NewGuid().ToString('N');type='native';name=('Workspace {0:D3}' -f $i);created='2026-01-01T00:00:00Z';updated='2026-01-01T00:00:00Z';color='#2563EB';favorite=($i -eq 1)}
 })
 $utf8 = New-Object Text.UTF8Encoding($false)
 $catalog=@{version=1;profiles=$items}
 if($Projects -gt 0){
 $catalog.library=@{version=1;limit=20;items=@(foreach($n in 1..$Projects){
 $id=$items[$n%$count].id
 @{name="Project $n";path="D:\Fictional\Project $n";profiles=@($id);preferred=$id}
 })}
 }
 [IO.File]::WriteAllText((Join-Path $data 'profiles.json'),($catalog|ConvertTo-Json -Depth 7),$utf8)
 [IO.File]::WriteAllText((Join-Path $data 'settings.json'),(@{version=1;tray=[bool]$Tray}|ConvertTo-Json),$utf8)
 [IO.File]::WriteAllText((Join-Path $data 'updates.json'),'{"Disabled":true}',$utf8)
 foreach ($pass in 1..2) {
  if($CheckUpdates -and $pass -eq 2){[IO.File]::WriteAllText((Join-Path $data 'updates.json'),'{"Disabled":false}',$utf8)}
  $start = [Diagnostics.Stopwatch]::StartNew()
  $savedLocal=$env:LOCALAPPDATA
  try {
   $env:LOCALAPPDATA=$dir
   $p = Start-Process -FilePath $exe -WorkingDirectory $dir -PassThru -WindowStyle Normal
  } finally {$env:LOCALAPPDATA=$savedLocal}
  try {
   do {
    Start-Sleep -Milliseconds 10
    $p.Refresh()
    if ($p.HasExited -or $start.Elapsed.TotalSeconds -gt 10) { throw 'No populated window' }
    $hwnd=$p.MainWindowHandle
   } until ($hwnd -ne 0 -and [Metrics]::SendMessage($hwnd,0x8002,0,0) -eq $count)
   $warm=$start.ElapsedMilliseconds
   if($CheckUpdates -and $pass -eq 2){
    $sampleStart=$p.TotalProcessorTime
    $peakPrivate=0
    $check=$null
    $record=Join-Path $data 'updates.json'
    do {
     Start-Sleep -Milliseconds 40
     $p.Refresh()
     $peakPrivate=[Math]::Max([long]$peakPrivate,[Metrics]::PrivateWS($p.Handle))
     if(Test-Path $record){$check=Get-Content -Raw $record | ConvertFrom-Json}
    }until($check.Status -or $start.Elapsed.TotalSeconds -gt 40)
    [pscustomobject]@{status=$check.Status;elapsedFromStartMs=$start.ElapsedMilliseconds;sampledPeakPrivate=$peakPrivate;cpuAfterLoadMs=($p.TotalProcessorTime-$sampleStart).TotalMilliseconds} | ConvertTo-Json
   }
   if($pass -eq 1){
    Start-Sleep -Seconds 10
    $p.Refresh()
    [pscustomobject]@{wsBytes=$p.WorkingSet64;privateCommit=$p.PrivateMemorySize64;privateTenSecondsLater=[Metrics]::PrivateWS($p.Handle)} | ConvertTo-Json
   }
   if($Tray){
    [void][Metrics]::SendMessage($hwnd,16,0,0)
    if($p.HasExited -or [Metrics]::IsWindowVisible($hwnd)){throw 'Expected hidden window'}
   }
   if ($pass -eq 2) {
    $p.Refresh()
    $cpu=$p.TotalProcessorTime
    $clock=[Diagnostics.Stopwatch]::StartNew()
    $ws=@()
    $private=@()
    while ($clock.Elapsed.TotalSeconds -lt $Seconds) {
     Start-Sleep -Milliseconds 1000
     $p.Refresh()
     $ws+=$p.WorkingSet64
     $private+=[Metrics]::PrivateWS($p.Handle)
    }
    $secondsActual=$clock.Elapsed.TotalSeconds
    $result=[ordered]@{tray=[bool]$Tray;bytes=(Get-Item $exe).Length;projects=$Projects;profiles=$count;warmMs=$warm;duration=$secondsActual;cpuOneCore=100*($p.TotalProcessorTime-$cpu).TotalSeconds/$secondsActual;averageWS=($ws|Measure-Object -Average).Average;peakWS=($ws|Measure-Object -Maximum).Maximum;privateWS=($private|Measure-Object -Average).Average;threads=$p.Threads.Count;handles=$p.HandleCount;responding=$p.Responding}
    $result.gdi=[Metrics]::GetGuiResources($p.Handle,0)
    $rect=New-Object Metrics+Rect
    $context=[Metrics]::SetThreadDpiAwarenessContext([IntPtr](-2))
    [void][Metrics]::GetWindowRect($hwnd,[ref]$rect)
    [void][Metrics]::SetThreadDpiAwarenessContext($context)
    $bitmap=New-Object Drawing.Bitmap(($rect.right-$rect.left),($rect.bottom-$rect.top))
    $graphics=[Drawing.Graphics]::FromImage($bitmap)
    $dc=$graphics.GetHdc()
    $ok=[Metrics]::PrintWindow($hwnd,$dc,2)
    $graphics.ReleaseHdc($dc)
    $graphics.Dispose()
    if ($ok -and !$Tray) { $bitmap.Save((Join-Path $root "dist\launcher-$count.png"),[Drawing.Imaging.ImageFormat]::Png) }
    $bitmap.Dispose()
   }
   if ($Tray) {
    [void](Open-TrayMenu)
    Select-TrayExit
    if (!$p.WaitForExit(5000) -or $p.ExitCode -ne 0){ throw 'Tray exit failed' }
   } elseif (!$p.CloseMainWindow() -or !$p.WaitForExit(5000)) { throw 'Close failed' }
   if ($pass -eq 2) {
    $result.exit=$p.ExitCode
    [pscustomobject]$result | ConvertTo-Json
   }
  } finally {if (!$p.HasExited) {$p.Kill()}}
 }
}
