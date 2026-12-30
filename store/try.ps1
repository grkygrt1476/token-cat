# Starts the program on this Windows, takes pictures of the desktop, and goes from one version to the next, to a broken one and back.
$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force out, out/run | Out-Null
$env:CGO_ENABLED = '0'
function Build($v, $to) {
  go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$v -X main.repo=" -o $to .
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
} finally {
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  if (Test-Path $log) { Get-Content $log -Encoding utf8; Copy-Item $log out/log.txt }
}
Remove-Item out/run -Recurse -Force -ErrorAction SilentlyContinue
if ($bad) { throw ($bad -join '; ') }
Write-Host 'all well'
