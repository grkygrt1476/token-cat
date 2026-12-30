# The real desktop apps on a clean Windows: does Token Cat find and start the program inside them? Nobody is signed in here.
$ErrorActionPreference = 'Continue'
New-Item -ItemType Directory -Force out | Out-Null
Get-Command claude, codex, winget -ErrorAction SilentlyContinue | ForEach-Object { "before: $($_.Source)" }
winget --version
winget source update --disable-interactivity | Select-Object -Last 3
'--- Claude'
winget install --id Anthropic.Claude -e --source winget --accept-package-agreements --accept-source-agreements --disable-interactivity | Select-Object -Last 6
'--- Codex'
winget install --id 9PLM9XGG6VKS -e --source msstore --accept-package-agreements --accept-source-agreements --disable-interactivity | Select-Object -Last 6
Get-AppxPackage | Where-Object Name -Match 'claude|codex|openai|chatgpt' | ForEach-Object { "package: $($_.PackageFullName) $($_.InstallLocation)" }
Get-StartApps | Where-Object Name -Match 'claude|codex|chatgpt' | ForEach-Object { "start: $($_.Name) $($_.AppID)"; Start-Process "shell:AppsFolder\$($_.AppID)" }
$places = "$env:APPDATA\Claude\claude-code", "$env:LOCALAPPDATA\Packages\Claude_*\LocalCache\Roaming\Claude\claude-code", "$env:LOCALAPPDATA\OpenAI\Codex\bin"
for ($n = 0; $n -lt 18; $n++) {
  Start-Sleep 10
  $found = @(Get-ChildItem $places -Recurse -Include claude.exe, codex.exe -ErrorAction SilentlyContinue)
  if (@($found.Name | Sort-Object -Unique).Count -eq 2) { break }
}
Start-Sleep 5
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$b = [Windows.Forms.SystemInformation]::VirtualScreen
$i = New-Object Drawing.Bitmap $b.Width, $b.Height
[Drawing.Graphics]::FromImage($i).CopyFromScreen(0, 0, 0, 0, $i.Size); $i.Save("$PWD/out/apps.png")
'--- processes'
Get-Process | Where-Object ProcessName -Match 'claude|codex|chatgpt' | ForEach-Object { "$($_.ProcessName) $($_.Path)" } | Sort-Object -Unique
$codex = (Get-AppxPackage OpenAI.Codex).InstallLocation + '\app\resources\codex.exe'
"--- the packaged codex from outside, as $(whoami), elevated: $(([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole('Administrators'))"
try { & $codex --version 2>&1 | Out-String } catch { "failed: $_" }
'without elevation:'
Set-Content "$env:PUBLIC\low.cmd" "@`"$codex`" --version > `"$env:PUBLIC\low.txt`" 2>&1`r`n@echo exit %errorlevel% >> `"$env:PUBLIC\low.txt`""
runas /trustlevel:0x20000 "$env:PUBLIC\low.cmd"; Start-Sleep 8; Get-Content "$env:PUBLIC\low.txt" -ErrorAction SilentlyContinue
(Get-Acl $codex).Access | ForEach-Object { "$($_.IdentityReference) $($_.FileSystemRights)" }
'--- what the apps say about their programs'
Get-ChildItem "$env:LOCALAPPDATA\Packages\OpenAI*\LocalCache\Local\Codex\Logs", "$env:APPDATA\Claude\logs" -Recurse -File -ErrorAction SilentlyContinue | ForEach-Object {
  "== $($_.FullName)"
  Select-String -Path $_.FullName -Pattern 'codex\.exe', 'OpenAI\\+Codex\\+bin', 'claude-code', 'CCD', 'cli.?path', 'binary' | Select-Object -First 15 | ForEach-Object { $_.Line.Substring(0, [Math]::Min(400, $_.Line.Length)) }
}
'--- Token Cat with the apps just as they were installed'
$env:CGO_ENABLED = '0'
go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=9.0 -X main.repo=" -o "$PWD/out/TokenCat.exe" .
Start-Process "$PWD/out/TokenCat.exe"
Start-Sleep 40
Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
Get-Content "$env:APPDATA\TokenCat\log.txt" -Encoding utf8
Remove-Item "$env:APPDATA\TokenCat\log.txt"
'--- as the apps leave them once they are in use: copies of the real programs at the places seen on a computer in use'
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\OpenAI\Codex\bin\0123456789abcdef" | Out-Null
Copy-Item $codex "$env:LOCALAPPDATA\OpenAI\Codex\bin\0123456789abcdef\codex.exe"
irm https://claude.ai/install.ps1 | iex 2>&1 | Select-Object -Last 5
$to = "$env:LOCALAPPDATA\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Roaming\Claude\claude-code\2.1.0\0123456789ab"
New-Item -ItemType Directory -Force $to | Out-Null
Copy-Item -LiteralPath "$HOME\.local\bin\claude.exe" "$to\claude.exe"
Remove-Item "$HOME\.local\bin\claude.exe", "$HOME\.local\share\claude" -Recurse -Force -ErrorAction SilentlyContinue
Get-ChildItem $places -Recurse -Include claude.exe, codex.exe -ErrorAction SilentlyContinue | ForEach-Object {
  $_.FullName
  try { & $_.FullName --version 2>&1 | Out-String } catch { "failed: $_" }
  if ($_.Name -eq 'claude.exe') { & $_.FullName auth status --json 2>&1 | Out-String } else { & $_.FullName login status 2>&1 | Out-String }
}
'--- Token Cat'
$env:CGO_ENABLED = '0'
go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=9.0 -X main.repo=" -o "$PWD/out/TokenCat.exe" .
Start-Process "$PWD/out/TokenCat.exe"
Start-Sleep 40
Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
Get-Content "$env:APPDATA\TokenCat\log.txt" -Encoding utf8
Remove-Item out/TokenCat.exe -ErrorAction SilentlyContinue
