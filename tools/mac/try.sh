#!/bin/bash
# Builds the Mac app, goes through it with pictures, and installs it with install.sh from a small server on this machine.
set -uo pipefail
cd "$(dirname "$0")/../.."
bad=()
mkdir -p out/pictures
defaults write -g AppleLanguages -array ko en # the pictures in Korean
./tools/mac/build.sh 9.0 grkygrt1476/none tryout || exit 1
(sleep 150; pkill -9 -x TokenCat) & watch=$! # it must not wait for ever
TOKENCAT_PICTURES="$PWD/out/pictures" out/TokenCat.app/Contents/MacOS/TokenCat > out/try.txt 2>&1
kill $watch 2>/dev/null
cat out/try.txt
grep -q 'tried out' out/try.txt || bad+=('it did not come to the end')
grep -q 'BAD' out/try.txt && bad+=('something did not work, see above')

# installed by the line from the README, the program starts and starts anew in the next version
rm -rf web && mkdir -p web/repos/me/x/releases/latest
./tools/mac/build.sh 9.1 me/x
cp out/TokenCat-mac.zip web/
sum=$(shasum -a 256 web/TokenCat-mac.zip | cut -d' ' -f1)
echo "{\"tag_name\":\"v9.1\",\"assets\":[{\"name\":\"TokenCat.exe\",\"browser_download_url\":\"x\",\"digest\":\"y\"},{\"name\":\"TokenCat-mac.zip\",\"browser_download_url\":\"http://127.0.0.1:8123/TokenCat-mac.zip\",\"digest\":\"sha256:$sum\"}]}" > web/repos/me/x/releases/latest/index.html
(cd web && python3 -m http.server 8123 >/dev/null 2>&1) & server=$!
sleep 2
export TOKENCAT_API=http://127.0.0.1:8123 TOKENCAT_REPO=me/x
bash < install.sh || bad+=('the installation failed')
sleep 6
pgrep -x TokenCat >/dev/null || bad+=('it does not run after the installation')
bash < install.sh || bad+=('installing over it failed')
sleep 5
[ "$(pgrep -x TokenCat | wc -l | tr -d ' ')" = 1 ] || bad+=('not one copy runs after installing twice')
pkill -x TokenCat
sed -i '' "s/sha256:${sum:0:6}/sha256:000000/" web/repos/me/x/releases/latest/index.html
bash < install.sh >/dev/null 2>&1 && bad+=('a changed file was installed')
kill $server
rm -rf web
cat "$HOME/Library/Application Support/TokenCat/log.txt"
for u in https://claude.ai/install.sh https://chatgpt.com/codex/install.sh https://x.ai/cli/install.sh https://antigravity.google/cli/install.sh https://gh.io/copilot-install; do
  echo "$(curl -sL -o /tmp/i.sh -w '%{http_code}' "$u") $u $(head -1 /tmp/i.sh | cut -c1-40)"
done
if [ "${SHOW_PICTURES:-}" = true ]; then # small pictures in the log itself, for whoever can only read that
  for f in out/pictures/*.png; do
    sips -s format jpeg -s formatOptions 70 --resampleWidth 1500 "$f" --out /tmp/p.jpg >/dev/null
    n=$(basename "$f" .png)
    base64 -i /tmp/p.jpg | tr -d '\n' | fold -w 4000 | while read -r l || [ -n "$l" ]; do echo "PIC $n $l"; done
  done
fi
if [ ${#bad[@]} -gt 0 ]; then printf 'BAD: %s\n' "${bad[@]}"; exit 1; fi
echo 'all well'
