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
'--- folders'
Get-ChildItem "$env:LOCALAPPDATA\OpenAI", "$env:APPDATA\Claude", "$env:LOCALAPPDATA\Packages\Claude_*\LocalCache\Roaming", "$env:LOCALAPPDATA\Packages\OpenAI*\LocalCache", "$env:LOCALAPPDATA\Claude*", "$env:USERPROFILE\.codex" -Recurse -Depth 4 -ErrorAction SilentlyContinue | Select-Object -First 200 | ForEach-Object FullName
'--- anything called claude.exe or codex.exe'
Get-ChildItem $env:LOCALAPPDATA, $env:APPDATA -Recurse -Include claude.exe, codex.exe -ErrorAction SilentlyContinue | ForEach-Object FullName
Get-AppxPackage | Where-Object Name -Match 'claude|codex|openai|chatgpt' | ForEach-Object { Get-ChildItem $_.InstallLocation -Recurse -Include claude.exe, codex.exe -ErrorAction SilentlyContinue } | ForEach-Object FullName
'--- started from outside'
foreach ($f in $found) {
  $f.FullName
  try { & $f.FullName --version 2>&1 | Out-String } catch { "failed: $_" }
  if ($f.Name -eq 'claude.exe') { & $f.FullName auth status --json 2>&1 | Out-String } else { & $f.FullName login status 2>&1 | Out-String }
}
'--- Token Cat'
$env:CGO_ENABLED = '0'
go -C src build -trimpath -ldflags "-H windowsgui -s -w -X main.version=9.0 -X main.repo=" -o "$PWD/out/TokenCat.exe" .
Start-Process "$PWD/out/TokenCat.exe"
Start-Sleep 40
Get-Process TokenCat -ErrorAction SilentlyContinue | Stop-Process -Force
Get-Content "$env:APPDATA\TokenCat\log.txt" -Encoding utf8
Remove-Item out/TokenCat.exe -ErrorAction SilentlyContinue
