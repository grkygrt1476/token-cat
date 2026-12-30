# Runs install.ps1 on this Windows against a small stand-in for GitHub: a first install, an update over a running one, a file that was
# tampered with, and the removal. Meant for both Windows PowerShell and PowerShell 7.
$ErrorActionPreference = 'Stop'
$env:CGO_ENABLED = '0'
$web = "$PWD\out\web"
New-Item -ItemType Directory -Force "$web\repos\me\cat\releases", out | Out-Null
$port = 8731
function Offer($v, $spoil) {
  go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=$v -X main.repo=" -o "$web\TokenCat.exe" .
  if ($LASTEXITCODE) { throw "build $v failed" }
  $sum = (Get-FileHash "$web\TokenCat.exe" -Algorithm SHA256).Hash.ToLower()
  if ($spoil) { $sum = '0' * 64 }
  $json = @{ tag_name = "v$v"; assets = @(@{ name = 'TokenCat.exe'; browser_download_url = "http://127.0.0.1:$port/TokenCat.exe"; digest = "sha256:$sum" }) } | ConvertTo-Json -Depth 5
  New-Item -ItemType Directory -Force "$web\repos\me\cat\releases\latest" | Out-Null
  [IO.File]::WriteAllText("$web\repos\me\cat\releases\latest\index.json", $json)
}
@'
import http.server, os, sys
os.chdir(sys.argv[1])
class H(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        if self.path.endswith('/latest'):
            b = open('repos/me/cat/releases/latest/index.json', 'rb').read()
            self.send_response(200); self.send_header('Content-Type', 'application/json; charset=utf-8'); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b)
        else:
            super().do_GET()
http.server.ThreadingHTTPServer(('127.0.0.1', int(sys.argv[2])), H).serve_forever()
'@ | Set-Content out/serve.py -Encoding ascii
$server = Start-Process python -ArgumentList 'out/serve.py', $web, $port -PassThru -WindowStyle Hidden
$env:TOKENCAT_API = "http://127.0.0.1:$port"
$env:TOKENCAT_REPO = 'me/cat'
$exe = "$env:LOCALAPPDATA\Programs\TokenCat\TokenCat.exe"
$log = "$env:APPDATA\TokenCat\log.txt"
$bad = @()
function Install { Get-Content install.ps1 -Raw -Encoding UTF8 | Invoke-Expression }
function Said($what) {
  for ($n = 0; $n -lt 25; $n++) {
    if ((Test-Path $log) -and (Get-Content $log -Raw -Encoding UTF8).Contains($what)) { return $true }
    Start-Sleep 1
  }
  return $false
}
try {
  Start-Sleep 2
  Remove-Item $log -Force -ErrorAction SilentlyContinue
  Offer '8.0'; Install
  if (-not (Said ' 8.0')) { $bad += '8.0 did not start after the installation' }
  Offer '8.1'; Install
  if (-not (Said ' 8.1')) { $bad += '8.1 did not start after the update' }
  if (@(Get-Process TokenCat -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }).Count -lt 1) { $bad += 'nothing runs after the update' }
  # two installations at the same moment: both must end well, and one whole program must be there
  $both = 1..2 | ForEach-Object { Copy-Item "$web\TokenCat.exe" "$PWD\out\setup$_.exe" -Force; Start-Process "$PWD\out\setup$_.exe" '--install' -PassThru }
  $both | ForEach-Object { $null = $_.Handle; $_.WaitForExit(90000) | Out-Null; if ($_.ExitCode -ne 0) { $bad += "one of two installations at once ended with $($_.ExitCode)" } }
  if ((Get-FileHash $exe).Hash -ne (Get-FileHash "$web\TokenCat.exe").Hash) { $bad += 'the program is not whole after two installations at once' }
  Start-Sleep 4
  $was = (Get-FileHash $exe).Hash
  Offer '8.2' $true; Install
  if ((Get-FileHash $exe).Hash -ne $was) { $bad += 'a file that does not match was installed' }
  if (-not (Test-Path (Join-Path ([Environment]::GetFolderPath('Programs')) 'TokenCat.lnk'))) { $bad += 'no entry in the Start menu' }
  $entry = Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\TokenCat' -ErrorAction SilentlyContinue
  if ($entry.DisplayVersion -ne '8.1') { $bad += "the list of apps says '$($entry.DisplayVersion)', not 8.1" }
  $gone = Start-Process cmd.exe -ArgumentList '/d', '/c', "`"$($entry.QuietUninstallString)`"" -Wait -PassThru -WindowStyle Hidden
  Start-Sleep 3
  if (Test-Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\TokenCat') { $bad += 'it is still in the list of apps after the removal' }
  if (Test-Path (Split-Path $exe)) { $bad += 'the folder is still there after the removal' }
  if (Get-Process TokenCat -ErrorAction SilentlyContinue) { $bad += 'it still runs after the removal' }
} finally {
  Stop-Process -Id $server.Id -Force -ErrorAction SilentlyContinue
  Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
  if (Test-Path $log) { Get-Content $log -Encoding UTF8 }
}
if ($bad) { throw ($bad -join '; ') }
Write-Host 'the installer does well'
