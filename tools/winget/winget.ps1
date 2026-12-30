# Writes the four files that the winget catalog needs for a published version, into out/winget. Usage: ./tools/winget/winget.ps1 1.7 [path of the exe]
param([Parameter(Mandatory)][string]$Version, [string]$File)
$ErrorActionPreference = 'Stop'
$id = 'grkygrt1476.TokenCat'
$url = "https://github.com/grkygrt1476/token-cat/releases/download/v$Version/TokenCat.exe"
if (-not $File) {
  $File = Join-Path ([IO.Path]::GetTempPath()) "TokenCat-$Version.exe"
  Invoke-WebRequest $url -OutFile $File -UseBasicParsing
}
$sum = (Get-FileHash $File -Algorithm SHA256).Hash
$dir = "out/winget/$Version"
New-Item -ItemType Directory -Force $dir | Out-Null
function Put($name, $text) { [IO.File]::WriteAllText((Join-Path (Get-Location) "$dir/$name"), $text.Trim() + "`n", [Text.UTF8Encoding]::new($false)) }
$m = '1.10.0'
$license = if ([version]$Version -le [version]'1.7') { 'MIT' } else { 'PolyForm-Shield-1.0.0' } # 1.7 was published under MIT and stays so
Put "$id.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.version.$m.schema.json
PackageIdentifier: $id
PackageVersion: "$Version"
DefaultLocale: en-US
ManifestType: version
ManifestVersion: $m
"@
Put "$id.installer.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.installer.$m.schema.json
PackageIdentifier: $id
PackageVersion: "$Version"
Platform:
- Windows.Desktop
MinimumOSVersion: 10.0.17763.0
InstallerType: exe
Scope: user
InstallModes:
- silent
- silentWithProgress
InstallerSwitches:
  Silent: --install
  SilentWithProgress: --install
  Interactive: --install
UpgradeBehavior: install
ProductCode: TokenCat
Installers:
- Architecture: x64
  InstallerUrl: $url
  InstallerSha256: $sum
ManifestType: installer
ManifestVersion: $m
"@
Put "$id.locale.en-US.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.defaultLocale.$m.schema.json
PackageIdentifier: $id
PackageVersion: "$Version"
PackageLocale: en-US
Publisher: grkygrt1476
PublisherUrl: https://github.com/grkygrt1476
PublisherSupportUrl: https://github.com/grkygrt1476/token-cat/issues
PackageName: TokenCat
PackageUrl: https://github.com/grkygrt1476/token-cat
License: $license
LicenseUrl: https://github.com/grkygrt1476/token-cat/blob/v$Version/LICENSE
ShortDescription: AI plan usage dashboard, with a cat
Description: Shows how much of your Claude, Codex (GPT), Gemini, Copilot and Grok limits is used, next to CPU, GPU and RAM, right in the Windows taskbar.
Moniker: tokencat
Tags:
- ai
- claude
- codex
- copilot
- gemini
- quota
- taskbar
- usage
ReleaseNotesUrl: https://github.com/grkygrt1476/token-cat/releases/tag/v$Version
ManifestType: defaultLocale
ManifestVersion: $m
"@
Put "$id.locale.ko-KR.yaml" @"
# yaml-language-server: `$schema=https://aka.ms/winget-manifest.locale.$m.schema.json
PackageIdentifier: $id
PackageVersion: "$Version"
PackageLocale: ko-KR
PackageName: 토큰캣
ShortDescription: AI 구독 사용량 대시보드 with 고양이
Description: Claude, Codex(GPT), Gemini, Copilot, Grok의 한도 사용량과 CPU, GPU, RAM을 Windows 작업 표시줄에서 한눈에 확인합니다.
ManifestType: locale
ManifestVersion: $m
"@
Get-ChildItem $dir | ForEach-Object { $_.FullName }
