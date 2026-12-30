#!/bin/bash
# Builds TokenCat.app for Apple and Intel processors, on a Mac with Xcode's command line tools and Go. Usage: tools/mac/build.sh [version] [repository] [go tags]
# Leaves out/TokenCat.app and out/TokenCat-mac.zip.
set -euo pipefail
cd "$(dirname "$0")/../.."
v=${1:-$(sed -n 's/^var version = "\(.*\)"/\1/p' src/app.go)}
repo=${2:-$(sed -n 's/^var repo = "\(.*\)"/\1/p' src/versions.go)}
app=out/TokenCat.app
rm -rf "$app" out/TokenCat-mac.zip out/icon.iconset
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" out/icon.iconset
export CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0
for arch in arm64 amd64; do
  clang=$([ $arch = arm64 ] && echo arm64 || echo x86_64)
  GOOS=darwin GOARCH=$arch CC="clang -arch $clang" go -C src build -trimpath -tags "${3:-}" -ldflags "-s -w -X main.version=$v -X main.repo=$repo" -o "$PWD/out/TokenCat-$arch" .
done
lipo -create -output "$app/Contents/MacOS/TokenCat" out/TokenCat-arm64 out/TokenCat-amd64
rm out/TokenCat-arm64 out/TokenCat-amd64
for s in 16 32 128 256 512; do
  sips -z $s $s docs/icon.png --out out/icon.iconset/icon_${s}x$s.png >/dev/null
  sips -z $((s * 2)) $((s * 2)) docs/icon.png --out out/icon.iconset/icon_${s}x$s@2x.png >/dev/null
done
iconutil -c icns -o "$app/Contents/Resources/TokenCat.icns" out/icon.iconset
rm -r out/icon.iconset
cat > "$app/Contents/Info.plist" <<P
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleIdentifier</key><string>io.github.grkygrt1476.tokencat</string>
<key>CFBundleName</key><string>TokenCat</string>
<key>CFBundleExecutable</key><string>TokenCat</string>
<key>CFBundleIconFile</key><string>TokenCat</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$v</string>
<key>CFBundleVersion</key><string>$v</string>
<key>CFBundleDevelopmentRegion</key><string>en</string>
<key>CFBundleLocalizations</key><array><string>en</string><string>ko</string></array>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>LSUIElement</key><true/>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
P
codesign --force --sign - "$app" # no certificate: signed for this file only, which Apple's processors ask for
ditto -c -k --keepParent "$app" out/TokenCat-mac.zip
echo "$v"
