param([switch]$Updates,[switch]$Final,[switch]$Settings,[switch]$GitHub,[switch]$Projects,[switch]$Stress,[int]$Cycles=100)
$cases=@('dark','light','empty','large')
if($Projects){$cases=@('dark','light','empty')}
if($GitHub){$cases=@('dark','light')}
if($Final -or $Settings -or $Stress){$cases=@('dark')}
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
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr SendMessage(IntPtr h,int m,IntPtr w,string text);
 [DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr w,IntPtr z,int x,int y,int width,int height,int flags);
 [DllImport("user32.dll")] public static extern int GetDpiForWindow(IntPtr w);
 [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr w);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr w);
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

$out=Join-Path $root 'dist\screenshots\phase4'
if($Projects){$out=Join-Path $root 'dist\screenshots\phase6'}
if($GitHub){$out=Join-Path $root 'dist\screenshots\phase7'}
if($Settings){$out=Join-Path $root 'dist\screenshots\phase8'}
if($Final){$out=Join-Path $root 'dist\screenshots\final'}
if($Updates){
 $out=Join-Path $root 'dist\screenshots\phase10'
 $cases=@('settings','current','available','detected','confirmation','completed','offline','rollback','sinhala')
 # Compile a disposable UI overlay. No fixture selection is built into the shipped application.
 $scratch=Join-Path $root ('.cache\update-ui-'+[guid]::NewGuid())
 New-Item -Path $scratch -ItemType Directory | Out-Null
 $source=Join-Path $root 'cmd\codexswitch\updates_windows.go'
 $mock=Join-Path $scratch 'preview.go'
 $utf8=New-Object Text.UTF8Encoding($false)
 $code=[IO.File]::ReadAllText($source)
 $fragment=@'
func initUpdates(){
 u:=&upgrades
 which:=os.Getenv("UPDATE_PREVIEW_CASE")
 u.state.Attempt=time.Now().Unix()
 u.state.Latest=version
 u.message="Up to date"
 switch which {
 case "settings":u.state=update.State{};u.message="Never checked"
 case "available","sinhala":
 u.state.Latest="v1.1.0"
 u.release=update.Release{Version:"v1.1.0",Date:time.Date(2026,12,12,0,0,0,0,time.UTC),Size:4800000,Notes:"Sample release - Easier profile switching and project selection."}
 u.offer=true;u.message="Update available"
 if which=="sinhala"{prefs.Language="si"}
 case "detected","confirmation":
 chooser=locationView{active:true,confirm:which=="confirmation",target:update.Instance{Path:"D:\\MyTools\\CodexSwitch.exe",Version:"v1.0.0"}}
 layout()
 set(detailText,chooser.target.Path)
 case "offline":u.state.Latest="";u.message="Offline or connection timed out"
 case "completed":u.message="Update completed"
 case "rollback":u.message="Rollback completed"
 }
}
'@
 $code=$code.Substring(0,$code.IndexOf('func initUpdates()'))+$fragment+[Environment]::NewLine+$code.Substring($code.IndexOf('func checkUpdates('))

 $code=$code.Replace('import (','import ("os";')
 [IO.File]::WriteAllText($mock,$code,$utf8)
 $overlay=Join-Path $scratch 'overlay.json'
 $ver=Join-Path $root 'internal\update\version.go'
 $verMock=Join-Path $scratch 'version.go'
 [IO.File]::WriteAllText($verMock,([IO.File]::ReadAllText($ver) -replace 'const Version = ".*"','const Version = "v1.0.1"'),$utf8)
 [IO.File]::WriteAllText($overlay,(@{Replace=@{$source=$mock;$ver=$verMock}}|ConvertTo-Json),$utf8)
 $previewExe=Join-Path $scratch 'CodexSwitch.exe'
 go build -overlay $overlay -ldflags '-s -w -H=windowsgui' -o $previewExe ./cmd/codexswitch
 if($LASTEXITCODE){throw 'Preview build failed'}
}
New-Item -Path $out -ItemType Directory -Force | Out-Null
function Capture-Window($name){
 Start-Sleep -Milliseconds 350
    $rect=New-Object Metrics+Rect
    $context=[Metrics]::SetThreadDpiAwarenessContext([IntPtr](-2))
    [void][Metrics]::GetWindowRect($hwnd,[ref]$rect)
    [void][Metrics]::SetThreadDpiAwarenessContext($context)
    $bitmap=New-Object Drawing.Bitmap(($rect.right-$rect.left),($rect.bottom-$rect.top))
    $graphics=[Drawing.Graphics]::FromImage($bitmap)
    $dc=$graphics.GetHdc()
    if($Final -or $Settings -or $GitHub){
        [void][Metrics]::PrintWindow($hwnd,$dc,2)
        Start-Sleep -Milliseconds 180
    }
    $ok=[Metrics]::PrintWindow($hwnd,$dc,2)
    $graphics.ReleaseHdc($dc)
    $graphics.Dispose()
    if ($ok) { $bitmap.Save((Join-Path $out "$name.png"),[Drawing.Imaging.ImageFormat]::Png) }
    $bitmap.Dispose()

}
function Click-Control([int]$id){
 $h=[Metrics]::GetDlgItem($hwnd,$id)
 if (!$h -or ![Metrics]::IsWindowVisible($h)){throw "Missing button $id"}
 for($i=0; $i -lt 100 -and ![Metrics]::IsWindowEnabled($h);$i++){Start-Sleep -Milliseconds 25}
 [void][Metrics]::SendMessage($h,245,0,0)
}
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
function Capture-Menu($name){
 $menu=Open-TrayMenu
 Start-Sleep -Milliseconds 350
 $rect=New-Object Metrics+Rect
 $context=[Metrics]::SetThreadDpiAwarenessContext([IntPtr](-2))
 [void][Metrics]::GetWindowRect($menu,[ref]$rect)
 $bitmap=New-Object Drawing.Bitmap(($rect.right-$rect.left),($rect.bottom-$rect.top))
 $graphics=[Drawing.Graphics]::FromImage($bitmap)
 $graphics.CopyFromScreen($rect.left,$rect.top,0,0,$bitmap.Size)
 [void][Metrics]::SetThreadDpiAwarenessContext($context)
 $bitmap.Save((Join-Path $out "$name.png"),[Drawing.Imaging.ImageFormat]::Png)
 $graphics.Dispose()
 $bitmap.Dispose()
}
function Resize-Probe([int]$w,[int]$h){
 $old=[Metrics]::SetThreadDpiAwarenessContext([IntPtr](-2))
 [void][Metrics]::SetWindowPos($hwnd,[IntPtr]::Zero,0,0,[int]($w*$scale),[int]($h*$scale),22)
 [void][Metrics]::SetThreadDpiAwarenessContext($old)
}
foreach ($case in $cases) {
 $dir = Join-Path $root ('.cache\bench-' + [guid]::NewGuid())
 $data = Join-Path $dir Data
 New-Item -ItemType Directory -Path $data -Force | Out-Null
 $exe = Join-Path $dir 'CodexSwitch.exe'
 if($Updates){Copy-Item -LiteralPath $previewExe -Destination $exe;$env:UPDATE_PREVIEW_CASE=$case}
 else{Copy-Item -LiteralPath (Join-Path $root 'dist\CodexSwitch.exe') -Destination $exe}

 $theme='dark'
 $count=5
 if ($case -eq 'light' -or ($Updates -and $case -in 'current','completed','confirmation','sinhala')){$theme='light'}
 if ($case -eq 'empty'){$count=0}
 if ($case -eq 'large'){$count=100}
 $items=@()
 $names=@('Atlas Studio','Personal','Client Portal','Design Tools','Sandbox')
 $folders=@('atlas-desktop','notes','client-portal','vector-kit','playground')
 $colors=@('#5355DB','#138361','#CE434B','#8051CD','#087E99')
 for($i=0;$i -lt $count;$i++){
 $n=$i%5
 $label=$names[$n]
 if ($count -gt 5){$label=('Workspace {0:D3}' -f ($i+1))}
 $item=@{id=[guid]::NewGuid().ToString('N');type='native';name=$label;created='2026-01-01T00:00:00Z';updated='2026-01-01T00:00:00Z';color=$colors[$n];favorite=($i -lt 2);lastLaunched=[DateTime]::UtcNow.AddMinutes(-16-$i*102).ToString('o');defaultProject=('D:\Projects\'+$folders[$n]);recent=@(('D:\Projects\'+$folders[$n]),'D:\Projects\website','D:\Projects\utilities')}
 if($i -eq 2){$item.type='legacy';$item.legacyNumber='2'}
 $items+=$item
 }
 $catalog=@{version=1;profiles=$items}
 if($Final -or $Projects -or $Settings){
 $library=@()
 $history=@()
 for($i=0;$i -lt $count;$i++){
 $path=$items[$i].defaultProject
 $history+=$path
 $items[$i].recent=@($path)
 $library+=@{name=@('Atlas Desktop','Field Notes','Client Portal','Vector Kit','Utilities')[$i];path=$path;profiles=@($items[$i].id);preferred=$items[$i].id;favorite=($i -eq 0 -or $i -eq 2);pinned=($i -eq 1);opened=$items[$i].lastLaunched}
 }
 $catalog.library=@{version=1;limit=20;items=$library;recent=$history}
 }
 if($GitHub){
 $fixture=Join-Path $dir 'Atlas'
 New-Item -ItemType Directory -Path $fixture | Out-Null
 $savedGit=@{}
 try {
    foreach($key in @('GIT_CONFIG_NOSYSTEM','GIT_CONFIG_GLOBAL','GIT_DIR','GIT_WORK_TREE','GIT_COMMON_DIR','GIT_INDEX_FILE','GIT_OBJECT_DIRECTORY','GIT_CONFIG_COUNT','GIT_CONFIG_PARAMETERS','GIT_CONFIG','GIT_TEMPLATE_DIR')){
        $savedGit[$key]=[Environment]::GetEnvironmentVariable($key,'Process')
        [Environment]::SetEnvironmentVariable($key,$null,'Process')
    }
    $env:GIT_CONFIG_NOSYSTEM='1'
    $env:GIT_CONFIG_GLOBAL='NUL'
    git -C $fixture init --template= -b main --quiet
    if($LASTEXITCODE -ne 0){throw 'Temporary repository unavailable'}
    git -C $fixture config --local user.name 'Example Author'
    if($LASTEXITCODE -ne 0){throw 'Temporary author unavailable'}
    git -C $fixture config --local user.email 'fixture@example.invalid'
    if($LASTEXITCODE -ne 0){throw 'Temporary email unavailable'}
 } finally {
    foreach($key in $savedGit.Keys){
        [Environment]::SetEnvironmentVariable($key,$savedGit[$key],'Process')
    }
 }
 [IO.File]::WriteAllText((Join-Path $fixture 'README.md'),'Sample project')
 $items[0].defaultProject=$fixture
 $items[0].recent=@($fixture)
 $catalog.library=@{version=1;limit=20;items=@(@{name='Atlas Desktop';path=$fixture;profiles=@($items[0].id);preferred=$items[0].id})}
 }
 $utf8=New-Object Text.UTF8Encoding($false)
 [IO.File]::WriteAllText((Join-Path $data 'profiles.json'),($catalog|ConvertTo-Json -Depth 7),$utf8)
 [IO.File]::WriteAllText((Join-Path $data 'settings.json'),(@{version=1;theme=$theme}|ConvertTo-Json),$utf8)
 [IO.File]::WriteAllText((Join-Path $data 'updates.json'),'{"Disabled":true}',$utf8)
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

 Start-Sleep -Milliseconds 350
 $scale=[Metrics]::GetDpiForWindow($hwnd)/96
 "DPI $scale $case"
 if($Updates){
 if($case -notin "detected","confirmation"){
 Click-Control 127
 Click-Control 711
 }
 Capture-Window $case
 continue
 }
 if($Final){
 Capture-Window 'dashboard'
 Click-Control 111
 Capture-Window 'create'
 Click-Control 128
 Click-Control 300
 Capture-Window 'projects'
 Click-Control 301
 Click-Control 400
 Capture-Window 'github'
 Click-Control 401
 Click-Control 127
 Capture-Window 'settings'
 Click-Control 770
 Click-Control 128
 Capture-Window 'sinhala'
 continue
 }
 if($Settings){
 Click-Control 127
 Capture-Window 'general'
 Click-Control 701
 Capture-Window 'appearance'
 Click-Control 726
 Click-Control 128
 Capture-Window 'compact'
 Click-Control 127
 Click-Control 770
 Click-Control 128
 Capture-Window 'sinhala'
 Click-Control 127
 Resize-Probe 600 590
 Capture-Window 'small-si'
 Resize-Probe 920 700
 Click-Control 770
 Click-Control 702
 Capture-Window 'profiles'
 Click-Control 774
 Capture-Window 'personalize'
 Click-Control 128
 Click-Control 704
 Capture-Window 'vscode'
 Click-Control 705
 Capture-Window 'codex'
 Click-Control 707
 Capture-Window 'shortcuts'
 Click-Control 706
 Capture-Window 'github'
 Click-Control 708
 Click-Control 791
 Capture-Window 'export'
 Click-Control 128
 $sample=Join-Path $dir 'sample.json'
 [IO.File]::WriteAllText($sample,'{"Format":"CodexSwitch metadata","Version":1,"Include":{"Projects":true,"Profiles":true},"People":[{"Name":"Atlas Studio"},{"Name":"Research"}],"Folders":[{"Name":"Field Notes"}]}',$utf8)
 [void][Metrics]::SendMessage([Metrics]::GetDlgItem($hwnd,804),12,[IntPtr]::Zero,$sample)
 Click-Control 793
 Capture-Window 'restore'
 Click-Control 128
 Click-Control 709
 Capture-Window 'diagnostics'
 Click-Control 710
 Capture-Window 'about'
 Click-Control 700
 Click-Control 725
 Click-Control 128
 [void][Metrics]::SendMessage($hwnd,16,0,0)
 if($p.HasExited -or [Metrics]::IsWindowVisible($hwnd)){throw 'Tray hide failed'}
 Capture-Menu 'tray-menu'
 [void][Metrics]::PostMessage($hwnd,0x1F,[IntPtr]::Zero,[IntPtr]::Zero)
 Start-Sleep -Milliseconds 300
 try {
  $env:LOCALAPPDATA=$dir
  $peer=Start-Process -FilePath $exe -WorkingDirectory $dir -PassThru -WindowStyle Normal
 } finally {$env:LOCALAPPDATA=$savedLocal}
 try {
  if(!$peer.WaitForInputIdle(5000)){throw 'Second launcher did not initialize'}
  Start-Sleep -Milliseconds 500
  if($peer.HasExited){throw 'Second launcher exited early'}
  [void](Open-TrayMenu)
  Select-TrayExit
  if(!$peer.WaitForExit(5000) -or $peer.ExitCode -ne 0){throw 'Peer shutdown failed'}
 }finally{if(!$peer.HasExited){$peer.Kill()}}
 if(!$p.WaitForExit(5000) -or $p.ExitCode -ne 0){throw 'Tray exit failed'}
 'Tray shutdown verified'
 continue
 }
 if($Stress){
 foreach($i in 0..$Cycles){
 Click-Control 127
 Click-Control 701
 Click-Control (161+$i%2)
 Click-Control 128
 Click-Control 111
 Click-Control 128
 Resize-Probe (800+($i%2)*100) 680
 Start-Sleep -Milliseconds 90
 if($i%10 -eq 0){$p.Refresh()
 "Cycle $i GDI $([Metrics]::GetGuiResources($p.Handle,0)) handles $($p.HandleCount) threads $($p.Threads.Count) responding $($p.Responding)"}
 }
 }else{
 if($GitHub){
 Click-Control 400
 Capture-Window "github-$case"
 if($case -eq 'dark'){
 Click-Control 404
 Capture-Window 'accounts'
 Click-Control 401
 Click-Control 414
 Click-Control 600
 Capture-Window 'preferences'
 Click-Control 401
 Click-Control 405
 Capture-Window 'repositories'
 Click-Control 406
 Capture-Window 'clone'
 Click-Control 401
 Click-Control 432
 for($i=0;$i -lt 150 -and ![Metrics]::IsWindowVisible([Metrics]::GetDlgItem($hwnd,2003));$i++){Start-Sleep -Milliseconds 50}
 Click-Control 2003
 Click-Control 425
 for($i=0;$i -lt 200 -and ![Metrics]::IsWindowVisible([Metrics]::GetDlgItem($hwnd,426));$i++){Start-Sleep -Milliseconds 50}
 Capture-Window 'local-git'
 Click-Control 426
 Capture-Window 'changes'
 Click-Control 401
 Click-Control 429
 Capture-Window 'worktree'
 }
 continue
 }
 if($Projects){
 Click-Control 300
 for($i=0;$i -lt 100 -and ![Metrics]::IsWindowVisible([Metrics]::GetDlgItem($hwnd,302));$i++){Start-Sleep -Milliseconds 50}
 Capture-Window "projects-$case"
 if($case -eq 'dark'){
 Click-Control 302
 Capture-Window 'add-project'
 Click-Control 331
 Click-Control 304
 Capture-Window 'recent-projects'
 Click-Control 304
 Click-Control 2003
 Click-Control 311
 Capture-Window 'profile-selection'
 Click-Control 331
 Click-Control 330
 Start-Sleep -Milliseconds 400
 Capture-Window 'missing-project'
 Click-Control 331
 Click-Control 301
 Click-Control 1002
 Click-Control 308
 Start-Sleep -Milliseconds 400
 Capture-Window 'project-selection'
 }
 continue
 }
 Capture-Window $case
 if($case -eq 'dark'){
 Click-Control 111
 Capture-Window 'create'
 Click-Control 128
 Click-Control 1003
 Capture-Window 'menu'
 Click-Control 131
 Capture-Window 'edit'
 Click-Control 128
 Click-Control 127
 Capture-Window 'settings'
 Click-Control 128
 Click-Control 1002
 Capture-Window 'project'
 Click-Control 128
 Resize-Probe 610 610
 Capture-Window 'small'
 Resize-Probe 950 740
 Capture-Window 'high-dpi'
 }
 }
 }finally{
 if(!$p.HasExited){[void]$p.CloseMainWindow()
 if(!$p.WaitForExit(3000)){$p.Kill()}}
 }
}
