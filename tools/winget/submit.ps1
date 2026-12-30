# For the maintainer: offers the latest release to the winget catalog. In PowerShell:
#   irm https://raw.githubusercontent.com/grkygrt1476/token-cat/main/tools/winget/submit.ps1 | iex
# It writes the four catalog files, has winget check them, and hands them to Microsoft's own tool (wingetcreate), which signs you in to
# GitHub in your browser and opens a pull request in microsoft/winget-pkgs under your account.
# Only up to the check, without sending anything: $env:TOKENCAT_DRY = '1'
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue'
  $ko = (Get-UICulture).TwoLetterISOLanguageName -eq 'ko'
  function Say($k, $e) { if ($ko) { Write-Host "`n$k" -ForegroundColor Cyan } else { Write-Host "`n$e" -ForegroundColor Cyan } }
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
  $id = 'grkygrt1476.TokenCat'
  $raw = 'https://raw.githubusercontent.com/grkygrt1476/token-cat/main'

  $release = Invoke-RestMethod 'https://api.github.com/repos/grkygrt1476/token-cat/releases/latest' -UseBasicParsing
  $v = $release.tag_name.TrimStart('v')
  $work = Join-Path ([IO.Path]::GetTempPath()) "TokenCat-winget-$([guid]::NewGuid().ToString('N'))"
  New-Item -ItemType Directory $work | Out-Null
  Push-Location $work
  try {
    Say "1. $v 등록 파일을 만듭니다" "1. Writing the catalog files for $v"
    & ([scriptblock]::Create((Invoke-RestMethod "$raw/tools/winget/winget.ps1" -UseBasicParsing))) -Version $v
    $dir = Join-Path $work "out\winget\$v"

    Say '2. 형식을 확인합니다' '2. Checking them'
    winget validate --manifest $dir --disable-interactivity
    if ($LASTEXITCODE -ne 0) { Say '형식에 문제가 있어 멈췄습니다.' 'Stopped: the files are not right.'; return }
    if ($env:TOKENCAT_DRY -eq '1') { Say '여기까지 시험했습니다. 보낸 것은 없습니다.' 'That was the trial. Nothing was sent.'; return }

    if (-not (Get-Command wingetcreate -ErrorAction SilentlyContinue)) {
      Say '3. 마이크로소프트의 신청 도구를 설치합니다' "3. Installing Microsoft's submission tool"
      winget install --id Microsoft.WingetCreate -e --source winget
      if (-not (Get-Command wingetcreate -ErrorAction SilentlyContinue)) { Say '설치했으면 PowerShell을 새로 열고 같은 줄을 다시 붙여넣으세요.' 'If it was installed, open a new PowerShell and paste the same line again.'; return }
    }
    Say '4. 신청합니다. 깃허브 로그인을 물으면 화면의 안내를 따라 하세요. 끝나면 신청 페이지가 열립니다.' '4. Sending. Follow the instructions if it asks you to sign in to GitHub. The pull request opens when it is done.'
    wingetcreate submit --prtitle "New package: $id version $v" $dir
  } finally { Pop-Location }
}
