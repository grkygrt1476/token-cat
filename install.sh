#!/bin/bash
# TokenCat installer for the Mac. In the Terminal:
#   curl -fsSL https://raw.githubusercontent.com/grkygrt1476/token-cat/main/install.sh | bash
# It gets the latest release from GitHub, checks it against the SHA-256 GitHub gives, and puts TokenCat.app in the Applications folder.
# A certain version: TOKENCAT_VERSION=1.8   Another repository (a fork): TOKENCAT_REPO=you/token-cat
main() {
  set -euo pipefail
  local ko=0 repo api which tmp i name url sum v to
  defaults read -g AppleLanguages 2>/dev/null | sed -n 2p | grep -q ko && ko=1
  say() { if [ $ko = 1 ]; then echo "$1"; else echo "$2"; fi; }
  repo=${TOKENCAT_REPO:-grkygrt1476/token-cat}
  api=${TOKENCAT_API:-https://api.github.com} # changed only by the checks on GitHub
  which=latest
  [ -n "${TOKENCAT_VERSION:-}" ] && which="tags/v${TOKENCAT_VERSION#v}"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  say '토큰캣을 다운로드하는 중...' 'Downloading TokenCat...'
  if ! curl -fsSL "$api/repos/$repo/releases/$which" -o "$tmp/release.json"; then
    say 'GitHub에서 릴리스를 찾을 수 없습니다.' 'No release was found on GitHub.'; exit 1
  fi
  field() { plutil -extract "$1" raw -o - "$tmp/release.json" 2>/dev/null || true; }
  url='' sum=''
  for i in 0 1 2 3 4 5 6 7 8 9; do
    name=$(field "assets.$i.name")
    if [ "$name" = TokenCat-mac.zip ]; then
      url=$(field "assets.$i.browser_download_url")
      sum=$(field "assets.$i.digest")
      break
    fi
  done
  if [ -z "$url" ] || ! [[ "$sum" =~ ^sha256:[0-9a-f]{64}$ ]]; then
    say '이 버전에는 Mac용 설치 파일이 없습니다.' 'This release has no file for the Mac.'; exit 1
  fi
  curl -fsSL "$url" -o "$tmp/TokenCat-mac.zip"
  if [ "$(shasum -a 256 "$tmp/TokenCat-mac.zip" | cut -d' ' -f1)" != "${sum#sha256:}" ]; then
    say '파일 검증에 실패해 설치를 중단했습니다.' 'Stopped: the download does not match the file on GitHub.'; exit 1
  fi
  ditto -x -k "$tmp/TokenCat-mac.zip" "$tmp/new"
  to=/Applications
  [ -w "$to" ] || { to=$HOME/Applications; mkdir -p "$to"; }
  pkill -x TokenCat 2>/dev/null && sleep 1
  rm -rf "$to/TokenCat.app"
  ditto "$tmp/new/TokenCat.app" "$to/TokenCat.app"
  open "$to/TokenCat.app"
  v=$(field tag_name)
  say "토큰캣 ${v#v} 설치가 완료되었습니다. 메뉴 막대에서 확인하세요. 제거: $to 에서 TokenCat을 휴지통으로 이동" "TokenCat ${v#v} is installed. You will find it in the menu bar. To uninstall, move TokenCat from $to to the Trash."
}
main
