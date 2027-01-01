#!/usr/bin/env bash
# Run on Linux after scripts/build.sh all. Package only allowlisted files.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(node -p "require('./frontend/package.json').version")
prefix=CraftCloud-v$version
mkdir -p release
out="$(pwd)/release"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

[[ $(bin/craftcloud --version) == "CraftCloud $version" ]]
grep -q "<string>$version</string>" bin/CraftCloud.app/Contents/Info.plist
for platform in linux/amd64 windows/amd64 darwin/arm64; do
  CGO_ENABLED=0 GOOS=${platform%/*} GOARCH=${platform#*/} go list -tags purego -deps \
    -f '{{with .Module}}{{if .Version}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}' .
done | LC_ALL=C sort -u > "$work/modules"
{
  echo "Go $(go env GOVERSION)"
  cat "$(go env GOROOT)/LICENSE"
  while read -r module tag directory; do
    printf '\n----- %s %s -----\n' "$module" "$tag"
    found=no
    for license in "$directory"/LICENSE* "$directory"/NOTICE* "$directory"/COPYING*; do
      if [[ -f "$license" ]]; then
        cat "$license"
        printf '\n'
        found=yes
      fi
    done
    if [[ "$found" == no ]]; then echo "Missing notice for $module" >&2; exit 1; fi
  done < "$work/modules"
} > bin/Go.txt
common="$work/common"
mkdir -p "$common/licenses"
cp LICENSE.txt docs/INSTALL.md "$common/"
cp docs/licenses/*.txt bin/Go.txt "$common/licenses/"
linux="$prefix-linux-x64"
mac="$prefix-macos-arm64"
win="$prefix-windows-x64-setup"
cp -R "$common" "$work/$linux"
cp -R "$common" "$work/$mac"
cp bin/craftcloud bin/cc.png scripts/install-linux.sh "$work/$linux/"
cp scripts/Install.command "$work/$mac/"
app="$work/$mac/CraftCloud.app/Contents"
mkdir -p "$app/MacOS" "$app/Resources"
cp bin/CraftCloud.app/Contents/MacOS/CraftCloud "$app/MacOS/"
cp bin/CraftCloud.app/Contents/Info.plist "$app/"
cp bin/CraftCloud.app/Contents/Resources/CraftCloud.icns "$app/Resources/"
cp -R "$common/licenses" "$common/LICENSE.txt" "$app/Resources/"
chmod 755 "$work/$linux"/{craftcloud,install-linux.sh} "$app/MacOS/CraftCloud" "$work/$mac/Install.command"
(cd "$work"; tar -czf "$out/$linux.tar.gz" "$linux"; zip -qr "$mac.zip" "$mac"; mv "$mac.zip" "$out/")
makensis -INPUTCHARSET UTF8 -V3 "-DVERSION=$version" scripts/windows.nsi
(cd release
  sha256sum "$linux.tar.gz" "$mac.zip" "$win.exe" > SHA256SUMS.txt
  sha256sum --check SHA256SUMS.txt
)
