#!/usr/bin/env bash
# Install for the current user. Keep the desktop entry valid after removing the archive.
set -euo pipefail
cd "$(dirname "$0")"
if [[ ! -x craftcloud && -x ../bin/craftcloud ]]; then cd ../bin; fi
[[ -x craftcloud && -f cc.png ]] || { echo "Missing craftcloud or cc.png" >&2; exit 1; }
[[ $(uname -s) == Linux && $(uname -m) == x86_64 ]] || { echo "Linux x86-64 required." >&2; exit 1; }
media=no
gui=no
case "${1:-}" in
  --with-ffmpeg) media=yes ;;
  --without-ffmpeg) ;;
  "")
    if command -v zenity >/dev/null && [[ -n ${DISPLAY:-}${WAYLAND_DISPLAY:-} ]]; then
      gui=yes
      choice=$(zenity --list --checklist --title="CraftCloud" --width=520 --height=265 \
        --text="安装到当前用户的应用菜单。可选组件从 GitHub 下载并校验，已有可用版本会直接复用。" \
        --column="" --column="可选组件" FALSE "FFmpeg · 视频缩略图与音视频预览（约 59 MiB）" \
        --ok-label="安装" --cancel-label="取消") || exit 0
      if [[ -n "$choice" ]]; then media=yes; fi
    elif [[ -t 0 ]]; then
      read -rp "同时安装 FFmpeg 以启用音视频预览？ / Install FFmpeg from GitHub (~59 MiB)? [y/N] " choice || choice=n
      if [[ "$choice" == [yY]* ]]; then media=yes; fi
    fi ;;
  *) echo "Usage: $0 [--with-ffmpeg|--without-ffmpeg]" >&2; exit 2 ;;
esac

id=cc.craftcloud.desktop.v3
data="${XDG_DATA_HOME:-$HOME/.local/share}"
icons="$data/icons/hicolor/256x256/apps"
apps="$data/applications"
target="$data/craftcloud"
mkdir -p "$target" "$icons" "$apps"
tmp=$(mktemp "$target/.craftcloud.XXXXXX")
trap 'rm -f -- "$tmp"' EXIT
install -m 755 craftcloud "$tmp"
mv -f "$tmp" "$target/craftcloud"
install -m 644 cc.png "$icons/$id.png"
if [[ -f LICENSE.txt ]]; then install -m 644 LICENSE.txt "$target/"; fi
if [[ -d licenses ]]; then mkdir -p "$target/licenses"; install -m 644 licenses/*.txt "$target/licenses/"; fi
binary="$target/craftcloud"
quoted=$(printf '%s' "$binary" | sed -e 's/[%]/%%/g' -e 's/["$`\\]/\\\\&/g' -e 's/\\/\\\\/g')
cat > "$apps/$id.desktop" <<DESKTOP
[Desktop Entry]
Type=Application
Name=CraftCloud
Exec="$quoted"
Icon=$id
StartupWMClass=$id
Terminal=false
Categories=Network;FileTransfer;
DESKTOP
if command -v update-desktop-database >/dev/null; then update-desktop-database "$apps" || true; fi
msg="CraftCloud 已安装。 / Installed: $binary"
if [[ "$media" == yes ]]; then
  echo "Checking or downloading FFmpeg..."
  install_media() {
    if [[ "$gui" == yes ]]; then
      "$binary" --install-ffmpeg | zenity --progress --pulsate --no-cancel --auto-close --title="CraftCloud" --text="正在检测、下载并校验 FFmpeg…"
    else
      "$binary" --install-ffmpeg
    fi
  }
  if install_media; then
    msg+=$'\nFFmpeg 已就绪。 / Ready.'
  else
    msg+=$'\nFFmpeg 安装失败，可在设置中重试。 / FFmpeg failed. Retry from Settings.'
  fi
fi
printf '%s\n' "$msg"
if [[ "$gui" == yes ]]; then zenity --info --no-markup --title="CraftCloud" --text="$msg"; fi
