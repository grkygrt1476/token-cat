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

  Say '토큰캣을 다운로드하는 중...' 'Downloading TokenCat...'
  $which = if ($env:TOKENCAT_VERSION) { 'tags/v' + $env:TOKENCAT_VERSION.TrimStart('v') } else { 'latest' }
  try { $release = Invoke-RestMethod "$api/repos/$repo/releases/$which" -UseBasicParsing }
  catch { Say "GitHub에서 릴리스를 찾을 수 없습니다: $_" "No release was found on GitHub: $_"; return }
  $file = $release.assets | Where-Object { $_.name -like '*.exe' } | Select-Object -First 1
  if (-not $file -or $file.digest -notmatch '^sha256:([0-9a-fA-F]{64})$') {
    Say '방금 공개된 버전이라 설치 파일을 준비하는 중입니다. 5분 뒤에 다시 실행해 주세요.' 'This version was only just published and its file is not there yet. Try again in five minutes.'; return
  }
  $sum = $Matches[1]

  $setup = Join-Path ([IO.Path]::GetTempPath()) "TokenCat-$([guid]::NewGuid().ToString('N')).exe"
  try {
    Invoke-WebRequest $file.browser_download_url -OutFile $setup -UseBasicParsing
    if ((Get-FileHash $setup -Algorithm SHA256).Hash -ne $sum) {
      Say '파일 검증에 실패해 설치를 중단했습니다.' 'Stopped: the download does not match the file on GitHub.'; return
    }
    $done = Start-Process $setup '--install' -Wait -PassThru
    if ($done.ExitCode -ne 0) {
      Say "설치에 실패했습니다. 로그: $env:APPDATA\TokenCat\log.txt" "It could not be installed. See $env:APPDATA\TokenCat\log.txt."; return
    }
  } finally { Remove-Item $setup -Force -ErrorAction SilentlyContinue }
  $v = $release.tag_name.TrimStart('v')
  Say "토큰캣 $v 설치가 완료되었습니다. 작업 표시줄에서 확인하세요. 제거: Windows 설정 > 설치된 앱 > TokenCat" "TokenCat $v is installed. You will find it in your taskbar. To uninstall: Windows Settings > Installed apps > TokenCat"
}
