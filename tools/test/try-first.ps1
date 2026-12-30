# The way of somebody who has never used it: a double click on the downloaded file installs it, it starts with Windows from then on, a
# hidden widget comes back, and a connection that fails says so. For a throwaway machine: it blocks claude.ai for a moment.
param([Parameter(Mandatory)][string]$Exe)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type -Namespace First -Name Win -MemberDefinition @'
[StructLayout(LayoutKind.Sequential)] public struct Rect { public int L, T, R, B; }
[StructLayout(LayoutKind.Sequential)] public struct Pt { public int X, Y; }
[DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
[DllImport("user32.dll")] public static extern void mouse_event(uint what, int x, int y, uint data, UIntPtr extra);
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindowExW(IntPtr parent, IntPtr after, string name, string title);
[DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
[DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out Rect r);
[DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Pt p);
[DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr h, uint what);
[DllImport("user32.dll")] public static extern int GetWindowLongW(IntPtr h, int what);
[DllImport("user32.dll")] public static extern bool SetWindowPos(IntPtr h, IntPtr after, int x, int y, int w, int t, uint flags);
[DllImport("user32.dll")] public static extern bool PostMessageW(IntPtr h, uint m, IntPtr w, IntPtr l);
'@
[First.Win]::SetProcessDPIAware() | Out-Null
$data = "$env:APPDATA\TokenCat"
$there = "$env:LOCALAPPDATA\Programs\TokenCat\TokenCat.exe"
$run = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$apps = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\TokenCat'
$hosts = "$env:SystemRoot\System32\drivers\etc\hosts"
$bad = @()
New-Item -ItemType Directory -Force out | Out-Null
function Check($good, $what) { Write-Host "$(if ($good) { 'ok  ' } else { 'BAD ' }) $what"; if (-not $good) { $script:bad += $what } }
function Shown($class) {
  for ($h = [IntPtr]::Zero; ($h = [First.Win]::FindWindowExW([IntPtr]::Zero, $h, $class, [NullString]::Value)) -ne [IntPtr]::Zero;) { if ([First.Win]::IsWindowVisible($h)) { return $h } }
  return [IntPtr]::Zero
}
function Widget { (Shown 'TokenCatStrip') -ne [IntPtr]::Zero }
function Runs { @(Get-Process TokenCat -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $there }).Count -gt 0 }
function Quit { Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 1 }
function Starts { (Get-ItemProperty $run -ErrorAction SilentlyContinue).TokenCat }
function Glide($x, $y) { [First.Win]::SetCursorPos([int]$x, [int]$y) | Out-Null; [First.Win]::mouse_event(1, 1, 0, 0, [UIntPtr]::Zero); [First.Win]::mouse_event(1, -1, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 60 }
function Press($what) { [First.Win]::mouse_event($what, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 100 }
function Click($x, $y) { Glide $x $y; Start-Sleep -Milliseconds 400; Press 2; Press 4; Start-Sleep 1 }
function Picture($name) {
  $b = [Windows.Forms.SystemInformation]::VirtualScreen
  $i = New-Object Drawing.Bitmap $b.Width, $b.Height
  try { [Drawing.Graphics]::FromImage($i).CopyFromScreen($b.Left, $b.Top, 0, 0, $i.Size); $i.Save("$PWD\out\$name.png") } catch { Write-Host "no picture: $_" }
}
function Hide { # as the menu's "hide widget" leaves it
  Quit
  $s = Get-Content "$data\settings.json" -Raw | ConvertFrom-Json -AsHashtable
  $s.lang = 'ko'; $s.mute = $true
  foreach ($k in @($s.bars.Keys)) { $s.bars[$k].off = $true }
  $s | ConvertTo-Json -Depth 9 | Set-Content "$data\settings.json" -Encoding utf8NoBOM
  Start-Process explorer.exe $there; Start-Sleep 4
}
Quit
Remove-Item $data, "$env:APPDATA\AILimitLight", (Split-Path $there), $apps -Recurse -Force -ErrorAction SilentlyContinue
Remove-ItemProperty $run TokenCat -ErrorAction SilentlyContinue
$got = "$PWD\out\got\TokenCat.exe" # not the folder for downloads: the mark of the browser has to be enough
New-Item -ItemType Directory -Force (Split-Path $got) | Out-Null
Copy-Item $Exe $got -Force
$was = Get-Content $hosts -Raw
try {
  Start-Process $got; Start-Sleep 4
  Check (-not (Test-Path $there)) 'a copy that did not come from a browser just runs'
  Quit; Remove-Item $data -Recurse -Force
  Set-Content $got -Stream Zone.Identifier "[ZoneTransfer]`r`nZoneId=3"
  $env:SEE_MASK_NOZONECHECKS = '1' # the person has pressed "run anyway"
  Start-Process $got
  for ($n = 0; $n -lt 15 -and -not (Runs); $n++) { Start-Sleep 1 }
  Start-Sleep 3
  Check (Runs) 'a double click on the download installs it, and the installed one runs'
  Check (Widget) 'its widget shows'
  $r = New-Object First.Win+Rect; [First.Win]::GetWindowRect((Shown 'TokenCatCard'), [ref]$r) | Out-Null
  Check ($r.B - $r.T -gt 120) 'and the dashboard, the first time' # a balloon is lower
  Check (Test-Path (Join-Path ([Environment]::GetFolderPath('Programs')) 'TokenCat.lnk')) 'it is in the Start menu'
  Check (Test-Path $apps) 'it is in the list of installed apps'
  Check ((Starts) -eq "`"$there`"") "it starts with Windows: $(Starts)"
  Picture 'first-1-installed'
  $made = (Get-Item $there).LastWriteTimeUtc
  Start-Process $got; Start-Sleep 3
  Check ((Get-Item $there).LastWriteTimeUtc -eq $made -and (Runs)) 'a second double click opens the installed one'
  Remove-ItemProperty $run TokenCat
  Start-Process $got '--install' -Wait; Start-Sleep 3
  Check (-not (Starts)) 'turned off, it stays off when a version is installed over it'

  Hide
  Check (-not (Widget)) 'a hidden widget stays hidden at the start'
  Picture 'first-2-hidden'
  Start-Process explorer.exe $there; Start-Sleep 3
  Check (Widget) 'starting it again brings the widget back'
  Hide
  $main = [First.Win]::FindWindowExW([IntPtr]::Zero, [IntPtr]::Zero, 'TokenCatMain', [NullString]::Value)
  [First.Win]::PostMessageW($main, 0x8002, [IntPtr]1, [IntPtr]0x202) | Out-Null; Start-Sleep 2 # what a press on the tray icon sends
  Check (Widget) 'so does the tray icon'

  Add-Content $hosts "`r`n127.0.0.1 claude.ai"
  ipconfig /flushdns | Out-Null
  Remove-Item "$HOME\.local\bin\claude.exe" -ErrorAction SilentlyContinue
  Start-Process explorer.exe $there; Start-Sleep 2
  $r = New-Object First.Win+Rect; [First.Win]::GetWindowRect((Shown 'TokenCatCard'), [ref]$r) | Out-Null
  Click ($r.L + 259) ($r.T + 99)
  [Windows.Forms.SendKeys]::SendWait('y')
  $said = $false
  for ($n = 0; $n -lt 25 -and -not $said; $n++) {
    Start-Sleep 1
    $kids = @(Get-CimInstance Win32_Process -Filter "Name='powershell.exe'" | Where-Object { $_.CommandLine -like '*claude.ai/install.ps1*' })
    $said = $n -gt 8 -and $kids.Count -eq 1 # the installer has ended, and the window that ran it still stands
  }
  Picture 'first-3-failed'
  Check $said 'when the installer fails, its window stays'
  [Windows.Forms.SendKeys]::SendWait('{ENTER}'); Start-Sleep 2
  Check (-not (Get-CimInstance Win32_Process -Filter "Name='powershell.exe'" | Where-Object { $_.CommandLine -like '*claude.ai/install.ps1*' })) 'and Enter closes it'
} finally {
  Set-Content $hosts $was -NoNewline
  Quit
  if (Test-Path "$data\log.txt") { Get-Content "$data\log.txt" -Encoding utf8 -Tail 40 }
  if (Test-Path $there) { Start-Process $there '--uninstall' -Wait }
}
Check (-not (Starts) -and -not (Test-Path $there)) 'after the removal nothing is left that starts'
if ($bad) { throw ($bad -join '; ') }
Write-Host 'all well'
