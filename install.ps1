# TokenCat installer. In PowerShell:
#   irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.ps1 | iex
# It gets the latest release from GitHub, checks it against the SHA-256 GitHub gives, and has it install itself in your own programs
# folder. No administrator rights needed.
# A certain version: $env:TOKENCAT_VERSION = '1.7'   Another repository (a fork): $env:TOKENCAT_REPO = 'you/token-cat'
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # the bar makes Windows PowerShell download very slowly
  $ko = (Get-UICulture).TwoLetterISOLanguageName -eq 'ko'
  function Say($k, $e) { if ($ko) { Write-Host $k } else { Write-Host $e } }

  $repo = if ($env:TOKENCAT_REPO) { $env:TOKENCAT_REPO } else { 'grkygrt1476/token-cat' }
  $api = if ($env:TOKENCAT_API) { $env:TOKENCAT_API } else { 'https://api.github.com' } # changed only by the checks on GitHub
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

  Say '토큰캣을 받는 중...' 'Getting TokenCat...'
  $which = if ($env:TOKENCAT_VERSION) { 'tags/v' + $env:TOKENCAT_VERSION.TrimStart('v') } else { 'latest' }
  try { $release = Invoke-RestMethod "$api/repos/$repo/releases/$which" -UseBasicParsing }
  catch { Say "깃허브에서 받을 버전을 찾지 못했습니다: $_" "No release was found on GitHub: $_"; return }
  $file = $release.assets | Where-Object { $_.name -like '*.exe' } | Select-Object -First 1
  if (-not $file -or $file.digest -notmatch '^sha256:([0-9a-fA-F]{64})$') {
    Say '이 버전에는 확인할 수 있는 파일이 없습니다.' 'This release has no file that can be checked.'; return
  }
  $sum = $Matches[1]

  $setup = Join-Path ([IO.Path]::GetTempPath()) "TokenCat-$([guid]::NewGuid().ToString('N')).exe"
  try {
    Invoke-WebRequest $file.browser_download_url -OutFile $setup -UseBasicParsing
    if ((Get-FileHash $setup -Algorithm SHA256).Hash -ne $sum) {
      Say '받은 파일이 깃허브의 것과 달라서 멈췄습니다.' 'Stopped: the download does not match the file on GitHub.'; return
    }
    $done = Start-Process $setup '--install' -Wait -PassThru
    if ($done.ExitCode -ne 0) {
      Say "설치하지 못했습니다. 자세한 내용은 $env:APPDATA\TokenCat\log.txt 에 있습니다." "It could not be installed. See $env:APPDATA\TokenCat\log.txt."; return
    }
  } finally { Remove-Item $setup -Force -ErrorAction SilentlyContinue }
  $v = $release.tag_name.TrimStart('v')
  Say "토큰캣 $v 설치 끝. 작업 표시줄을 보세요. 지우려면 윈도우 설정의 [설치된 앱]에서 TokenCat을 제거하세요." "TokenCat $v is installed. Look at your taskbar. To remove it, use Installed apps in Windows Settings."
}
