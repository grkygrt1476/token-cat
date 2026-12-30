# Starts the program on this Windows, takes pictures of the desktop, and goes from one version to the next, to a broken one and back.
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force out, out/run | Out-Null
$env:CGO_ENABLED = '0'
function Build($v, $to) {
  go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$v -X main.repo=" -o $to .
  if ($LASTEXITCODE) { throw "build $v failed" }
}
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
function Picture($name) {
  $b = [Windows.Forms.SystemInformation]::VirtualScreen
  $i = New-Object Drawing.Bitmap $b.Width, $b.Height
  $g = [Drawing.Graphics]::FromImage($i)
  try { $g.CopyFromScreen($b.Left, $b.Top, 0, 0, $i.Size); $i.Save("$PWD/out/$name.png") } catch { Write-Host "no picture: $_" }
}
$data = "$env:APPDATA\TokenCat"
$log = "$data\log.txt"
function Said($what, $wait) {
  for ($n = 0; $n -lt $wait; $n++) {
    if ((Test-Path $log) -and (Select-String -Path $log -Pattern $what -SimpleMatch -Quiet -Encoding utf8)) { return $true }
    Start-Sleep 1
  }
  return $false
}
Add-Type -Namespace Test -Name Mouse -MemberDefinition @'
[DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
[DllImport("user32.dll")] public static extern void mouse_event(uint what, int x, int y, uint data, UIntPtr extra);
'@
[Test.Mouse]::SetProcessDPIAware() | Out-Null
function Point($x, $y) { [Test.Mouse]::SetCursorPos([int]$x, [int]$y) | Out-Null; [Test.Mouse]::mouse_event(1, 1, 0, 0, [UIntPtr]::Zero); [Test.Mouse]::mouse_event(1, -1, 0, 0, [UIntPtr]::Zero) }
function Click($x, $y, $right = $false) {
  Point $x $y
  Start-Sleep -Milliseconds 600
  foreach ($what in $(if ($right) { 8, 16 } else { 2, 4 })) { [Test.Mouse]::mouse_event($what, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 80 }
  Start-Sleep 1
}
function Key($keys) { [Windows.Forms.SendKeys]::SendWait($keys); Start-Sleep 1 }
function Chosen { (Get-Content "$data\settings.json" -Raw | ConvertFrom-Json -AsHashtable).bars[[Windows.Forms.Screen]::PrimaryScreen.DeviceName] }
$me = "$PWD\out\run\TokenCat.exe"
# someone who used it under its first name: the settings come along
$before = "$env:APPDATA\AILimitLight"
New-Item -ItemType Directory -Force $before | Out-Null
Set-Content "$before\settings.json" '{"bars":{},"fade":2,"ver":5}' -Encoding utf8NoBOM
Build '9.0' $me
New-Item -ItemType Directory -Force "$data\versions\9.1", "$data\versions\9.2" | Out-Null
Build '9.1' "$data\versions\9.1\TokenCat.exe"
Copy-Item "$env:SystemRoot\System32\whoami.exe" "$data\versions\9.2\TokenCat.exe" # ends at once: a version that does not run
$bad = @()
try {
  Start-Process $me
  if (-not (Said '시작 9.0' 20)) { $bad += 'it did not start' }
  Start-Sleep 10
  Picture '1-started'
  if (-not (Get-Process TokenCat -ErrorAction SilentlyContinue)) { $bad += 'it is not running after ten seconds' }
  Start-Process $me # a second start shows the card of the one that runs
  Start-Sleep 3
  Picture '1b-card'
  if (-not (Said '이전 이름의 설정을 가져옴' 1)) { $bad += 'the settings from the first name did not come along' }
  if (-not (Test-Path "$data\versions\9.0\TokenCat.exe")) { $bad += 'it did not keep a copy of itself' }
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 2
  Start-Process $me -ArgumentList '--try', '9.1'
  if (-not (Said '버전 9.1 켜짐=true' 60)) { $bad += 'the change to 9.1 did not work' }
  Start-Sleep 5
  Picture '2-changed'
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 2
  Start-Process $me -ArgumentList '--try', '9.2'
  if (-not (Said '버전 9.2 켜짐=false' 60)) { $bad += 'a broken version was not noticed' }
  Start-Sleep 5
  Picture '3-back'
  if (-not (Get-Process TokenCat -ErrorAction SilentlyContinue)) { $bad += 'the version before the broken one did not come back' }

  # an older copy runs, a newer one is opened from somewhere else: the newer one takes over, and only one is left
  Build '9.5' "$PWD\out\run\newer.exe"
  Start-Process "$PWD\out\run\newer.exe"
  if (-not (Said '시작 9.5' 20)) { $bad += 'the newer copy did not take over' }
  Start-Sleep 4
  if (Get-Process TokenCat -ErrorAction SilentlyContinue) { $bad += 'the older copy still runs beside the newer one' }
  Get-Process newer -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 1

  # the computer went off while the settings were written: the copy before is used. Off the taskbar, wide, see-through, in Korean
  $bar = @{ float = $true; placed = $true; x = 60; y = 60; at = -1; zoom = 1; vertical = $true; wide = 560; hidden = @{ grok = $true; cursor = $true; own = $true; gemini = $false; perplexity = $false; copilot = $false } }
  @{ ver = 5; lang = 'ko'; fade = 0; bars = @{ [Windows.Forms.Screen]::PrimaryScreen.DeviceName = $bar } } | ConvertTo-Json -Depth 9 | Set-Content "$data\settings.json.bak" -Encoding utf8NoBOM
  Set-Content "$data\settings.json" '{"bars":{"half' -Encoding utf8NoBOM
  Start-Process $me
  if (-not (Said '설정 파일이 깨져 있음, 이전 것 사용=true' 15)) { $bad += 'broken settings were not noticed' }
  Start-Sleep 7
  Picture '4-window'
  if (-not (Test-Json (Get-Content "$data\settings.json" -Raw) -ErrorAction SilentlyContinue)) { $bad += 'the settings are still broken' }
  Start-Process $me
  Start-Sleep 3
  Picture '5-window-card'

  # the buttons, pressed as a person does: + shows Grok, and hides the computer's readings
  Key '{ESC}'
  Point 90 300
  Point 77 344 # the first hour of the day
  Start-Sleep 1
  Picture '5b-hour'
  Point 515 232 # the cat
  Start-Sleep 1
  Picture '5c-talk'
  Point 700 600
  Start-Sleep 6
  Click 394 130
  Picture '6-add'
  Key '{DOWN 6}{ENTER}'
  Start-Sleep 2
  Picture '6b-added'
  if ((Chosen).hidden.grok -ne $false) { $bad += 'the + button did not add Grok' }
  Key '{ESC}'
  Click 394 130
  Key '{UP}{ENTER}'
  if ((Chosen).hidden.pc -ne $true) { $bad += 'the + button did not hide the readings' }
  # the menu, and from it the history of versions: from then on it knows of a later one, and the cat says so
  Click 200 300 $true
  Picture '7-menu'
  Key '{UP 2}{RIGHT}{ENTER}'
  Start-Sleep 1
  Picture '7b-history'
  Key '{ESC}'
  Start-Sleep 2
  Picture '7c-says'
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 1

  # in the taskbar: the pointer brings a button that hides the readings
  $bar = @{ at = 300; free = $true; zoom = 1; vertical = $true; hidden = @{ grok = $true; cursor = $true; own = $true; gemini = $true; perplexity = $true; copilot = $true } }
  @{ ver = 5; lang = 'ko'; bars = @{ [Windows.Forms.Screen]::PrimaryScreen.DeviceName = $bar } } | ConvertTo-Json -Depth 9 | Set-Content "$data\settings.json" -Encoding utf8NoBOM
  Start-Process $me
  Start-Sleep 7
  $screen = [Windows.Forms.Screen]::PrimaryScreen
  $top = $screen.WorkingArea.Bottom
  $k = [Math]::Min(($screen.Bounds.Bottom - $top - 8) / 38, 1.6)
  $x = 300 + 19 + 87 * $k
  Point ($x + 30) ($top + 20)
  Start-Sleep 1
  Point $x ($top + 7)
  Start-Sleep 1
  Picture '8-strip'
  Point 511 ($top + 24)
  Start-Sleep 1
  Picture '8a-talk'
  Click $x ($top + 7)
  Start-Sleep 1
  Picture '8b-hidden'
  if ((Chosen).hidden.pc -ne $true) { $bad += 'the x on the strip did not hide the readings' }
} finally {
  Get-Process TokenCat, newer -ErrorAction SilentlyContinue | Stop-Process -Force
  if (Test-Path $log) { Get-Content $log -Encoding utf8; Copy-Item $log out/log.txt }
}
Remove-Item out/run -Recurse -Force -ErrorAction SilentlyContinue
if ($env:SHOW_PICTURES -eq 'true') { # small pictures in the log itself, for whoever can only read that
  $jpeg = [Drawing.Imaging.ImageCodecInfo]::GetImageEncoders() | Where-Object MimeType -eq 'image/jpeg'
  $how = New-Object Drawing.Imaging.EncoderParameters 1
  $how.Param[0] = New-Object Drawing.Imaging.EncoderParameter ([Drawing.Imaging.Encoder]::Quality), 72L
  foreach ($f in Get-ChildItem out/*.png) {
    $i = [Drawing.Image]::FromFile($f.FullName)
    $m = New-Object IO.MemoryStream
    $i.Save($m, $jpeg, $how); $i.Dispose()
    $t = [Convert]::ToBase64String($m.ToArray())
    for ($n = 0; $n -lt $t.Length; $n += 4000) { Write-Host "PIC $($f.BaseName) $($t.Substring($n, [Math]::Min(4000, $t.Length - $n)))" }
  }
}
if ($bad) { throw ($bad -join '; ') }
Write-Host 'all well'
