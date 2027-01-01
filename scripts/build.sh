#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# The development sandbox may provide snap binaries without the snap launcher.
if ! go version >/dev/null 2>&1 && [[ -x /snap/go/current/bin/go ]]; then
  export GOROOT=/snap/go/current
  export PATH="$GOROOT/bin:$PATH"
fi
if ! node --version >/dev/null 2>&1 && [[ -x "$HOME/.cache/craftcloud/node/bin/node" ]]; then
  export PATH="$HOME/.cache/craftcloud/node/bin:$PATH"
fi
go version
node --version
export GOMAXPROCS="${GOMAXPROCS:-4}" GOMEMLIMIT="${GOMEMLIMIT:-2600MiB}"
(
  cd frontend
  npm ci --no-audit --no-fund
  npm run build
)
mkdir -p bin
version=$(node -p "require('./frontend/package.json').version")
mode="${1:-local}"
flags=()
if [[ "$mode" != "native" ]]; then
  flags=(-tags purego)
  export CGO_ENABLED=0
fi
go test "${flags[@]}" ./...
go vet "${flags[@]}" ./...

build_desktop() {
  local os="$1" arch="$2" output linker="-s -w -X main.version=$version"
  case "$os" in
    windows)
      output=bin/CraftCloud.exe
      linker="$linker -H windowsgui"
      go run ./scripts/icons windows "$arch" "craftcloud_windows_${arch}.syso" "$version" ;;
    darwin)
      local app=bin/CraftCloud.app/Contents
      mkdir -p "$app/MacOS" "$app/Resources"
      sed "s/@VERSION@/$version/g" scripts/Info.plist > "$app/Info.plist"
      go run ./scripts/icons darwin "$arch" "$app/Resources/CraftCloud.icns" "$version"
      output="$app/MacOS/CraftCloud" ;;
    linux)
      output=bin/craftcloud
      cp frontend/public/cc.png scripts/install-linux.sh bin/ ;;
    *) echo "Unsupported target $os" >&2; return 1 ;;
  esac
  echo "Building $os/$arch -> $output"
  GOOS="$os" GOARCH="$arch" go build -trimpath -buildvcs=false "${flags[@]}" -ldflags="$linker" -o "$output" .
}
case "$mode" in
  all)
    build_desktop linux amd64
    build_desktop windows amd64
    build_desktop darwin arm64 ;;
  local|native)
    build_desktop "$(go env GOOS)" "$(go env GOARCH)" ;;
  *) echo "Usage: bash scripts/build.sh [local|all|native]" >&2; exit 2 ;;
esac
