# The window off the taskbar, used as a person does: it stays in front, comes back when something pushes it behind the others, is
# dragged, goes back to the taskbar and comes off it again, and its pin lets it go behind and holds it in front.
param([Parameter(Mandatory)][string]$Exe, [switch]$BeforePin)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -Namespace Front -Name Win -MemberDefinition @'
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
[DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int how);
'@
[Front.Win]::SetProcessDPIAware() | Out-Null
$data = "$env:APPDATA\TokenCat"
$name = [Windows.Forms.Screen]::PrimaryScreen.DeviceName
$bad = @()
function Check($good, $what) { Write-Host "$(if ($good) { 'ok  ' } else { 'BAD ' }) $what"; if (-not $good) { $script:bad += $what } }
function Strip { # the program's window that shows; Windows makes no difference between its strip and its small window
  for ($h = [IntPtr]::Zero; ($h = [Front.Win]::FindWindowExW([IntPtr]::Zero, $h, 'TokenCatStrip', [NullString]::Value)) -ne [IntPtr]::Zero;) { if ([Front.Win]::IsWindowVisible($h)) { return $h } }
  return [IntPtr]::Zero
}
function Place { $r = New-Object Front.Win+Rect; [Front.Win]::GetWindowRect((Strip), [ref]$r) | Out-Null; return $r }
function InFront { # it is what the pointer would meet in its middle
  $r = Place; $p = New-Object Front.Win+Pt; $p.X = ($r.L + $r.R) / 2; $p.Y = ($r.T + $r.B) / 2
  $top = ([Front.Win]::GetWindowLongW((Strip), -20) -band 8) -ne 0
  $seen = [Front.Win]::GetAncestor([Front.Win]::WindowFromPoint($p), 2) -eq (Strip)
  Write-Host "     at $($r.L) $($r.T) $($r.R) $($r.B), topmost=$top, seen=$seen"
  return $seen
}
function Glide($x, $y) { [Front.Win]::SetCursorPos([int]$x, [int]$y) | Out-Null; [Front.Win]::mouse_event(1, 1, 0, 0, [UIntPtr]::Zero); [Front.Win]::mouse_event(1, -1, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 60 }
function Press($what) { [Front.Win]::mouse_event($what, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 100 }
function Click($x, $y) { Glide $x $y; Start-Sleep -Milliseconds 400; Press 2; Press 4; Start-Sleep 1 }
function Drag([int]$x, [int]$y, [int]$dx, [int]$dy) { Glide $x $y; Press 2; for ($i = 1; $i -le 10; $i++) { Glide ($x + $dx * $i / 10) ($y + $dy * $i / 10) }; Press 4; Start-Sleep 1 }
function Chosen { (Get-Content "$data\settings.json" -Raw | ConvertFrom-Json -AsHashtable).bars[$name] }

New-Item -ItemType Directory -Force $data | Out-Null
$hidden = @{ grok = $true; cursor = $true; own = $true; gemini = $true; perplexity = $true; copilot = $true }
@{ ver = 5; lang = 'ko'; mute = $true; bars = @{ $name = @{ float = $true; placed = $true; x = 200; y = 150; at = 300; zoom = 1; vertical = $true; hidden = $hidden } } } |
  ConvertTo-Json -Depth 9 | Set-Content "$data\settings.json" -Encoding utf8NoBOM
Remove-Item "$data\settings.json.bak" -ErrorAction SilentlyContinue
# another program's window, over all of the screen
$other = Start-Process powershell -PassThru -ArgumentList '-NoProfile', '-WindowStyle', 'Hidden', '-Command', 'Add-Type -AssemblyName System.Windows.Forms; $f = New-Object Windows.Forms.Form; $f.Text = ''other''; $f.WindowState = ''Maximized''; [Windows.Forms.Application]::Run($f)'
$desk = [Windows.Forms.Screen]::PrimaryScreen.WorkingArea
try {
  Start-Sleep 5
  Start-Process $Exe
  Start-Sleep 7
  Check (InFront) 'it starts in front of a window that fills the screen'
  Click ($desk.Right - 40) ($desk.Bottom - 40)
  Check (InFront) 'it stays in front when the other window is pressed'
  $shell = New-Object -ComObject Shell.Application
  $shell.ToggleDesktop(); Start-Sleep 3
  Check (InFront) 'it is in front while the desktop is shown'
  $shell.ToggleDesktop(); Start-Sleep 3
  Check (InFront) 'it is in front after the desktop was shown'
  [Front.Win]::SetWindowPos((Strip), [IntPtr]1, 0, 0, 0, 0, 0x13) | Out-Null
  Start-Sleep 3
  Check (InFront) 'it comes back when it was pushed behind the others'
  if (-not (InFront)) { [Front.Win]::SetWindowPos((Strip), [IntPtr](-1), 0, 0, 0, 0, 0x13) | Out-Null }

  $a = Place
  Drag ($a.L + 18) ($a.T + 15) 150 90
  $b = Place
  Check (($b.L - $a.L) -eq 150 -and ($b.T - $a.T) -eq 90) "its bar drags it: $($a.L),$($a.T) to $($b.L),$($b.T)"
  Drag ($b.L + 60) ($b.T + 70) -80 60
  $c = Place
  Check (($c.L - $b.L) -eq -80 -and ($c.T - $b.T) -eq 60) "its middle drags it: $($b.L),$($b.T) to $($c.L),$($c.T)"

  if (-not $BeforePin) {
    $pin = ($c.R - 168), ($c.T + 15)
    Click $pin[0] $pin[1]
    Check ((Chosen).loose -eq $true) 'the pin lets go'
    Check (InFront) 'and it stays where it was, in front, for now'
    Click ($desk.Right - 40) ($desk.Bottom - 40)
    Check (-not (InFront)) 'then a window that is pressed covers it'
    Start-Process $Exe
    Start-Sleep 3
    Check (InFront) 'starting the program again brings it to the front'
    [Windows.Forms.SendKeys]::SendWait('{ESC}')
    Start-Sleep 1
    Click $pin[0] $pin[1]
    Check ((Chosen).loose -ne $true) 'the pin holds again'
    Click ($desk.Right - 40) ($desk.Bottom - 40)
    Check (InFront) 'and it stays in front when the other window is pressed'
  }

  $c = Place
  Click ($c.R - 145) ($c.T + 15)
  Check ((Chosen).float -eq $false) 'its button puts it back on the taskbar'
  $d = Place
  Check ($d.T -ge $desk.Bottom - 2) "and there it stands: $($d.L),$($d.T),$($d.R),$($d.B)"
  Click ($d.L + 11) ($d.B - 7)
  Check ((Chosen).float -eq $true) 'its button takes it off again'
} finally {
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  Stop-Process -Id $other.Id -Force -ErrorAction SilentlyContinue
  if (Test-Path "$data\log.txt") { Get-Content "$data\log.txt" -Encoding utf8 -Tail 25 }
}
if ($bad) { throw ($bad -join '; ') }
Write-Host 'all well'
