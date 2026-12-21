param([string]$Version)
$ErrorActionPreference='Stop'
if(!$Version){$Version=go run ./scripts/version}
$file=Get-Item -LiteralPath (Join-Path $PSScriptRoot '..\dist\CodexSwitch.exe')
$info=$file.VersionInfo
if($info.ProductVersion -cne $Version -or $info.FileVersion -cne $Version -or $info.CompanyName -cne 'Sakith Wijesinghe' -or $info.OriginalFilename -cne 'CodexSwitch.exe'){throw 'Invalid executable version metadata'}
if(!('EmbeddedIcon' -as [type])){
 Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class EmbeddedIcon {
 [DllImport("kernel32.dll", CharSet=CharSet.Unicode)]
 static extern IntPtr LoadLibraryEx(string file, IntPtr reserved, uint flags);
 [DllImport("kernel32.dll", EntryPoint="FindResourceW")]
 static extern IntPtr FindResource(IntPtr module, IntPtr id, IntPtr type);
 [DllImport("kernel32.dll")]
 static extern bool FreeLibrary(IntPtr module);
 public static bool Present(string file) {
  var module=LoadLibraryEx(file,IntPtr.Zero,2);
  if(module==IntPtr.Zero) return false;
  try { return FindResource(module,(IntPtr)1,(IntPtr)14)!=IntPtr.Zero; }
  finally { FreeLibrary(module); }
 }
}
'@
}
if(![EmbeddedIcon]::Present($file.FullName)){throw 'Missing embedded application icon group'}
$pe=[IO.File]::ReadAllBytes($file.FullName)
$header=[BitConverter]::ToInt32($pe,60)
if([BitConverter]::ToUInt16($pe,$header+4) -ne 0x8664){throw 'Expected AMD64'}
# Go's crypto packages can link a 32 MiB scratch array that stays resident when read.
$image=[BitConverter]::ToUInt32($pe,$header+80)
if($image -gt 16MB){throw "Loaded image reserves $image bytes"}
"$Version - $($file.Length) bytes, $image bytes loaded image"
if($file.Length -gt 10000000){throw 'Executable exceeds maximum size'}
