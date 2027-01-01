#!/bin/bash
# Finder launcher, macOS Apple Silicon. Install only in this user's Applications.
set -euo pipefail
cd "$(dirname "$0")"
[[ -x CraftCloud.app/Contents/MacOS/CraftCloud ]] || { echo "Missing CraftCloud.app"; exit 1; }
[[ "$(uname -s)" == Darwin && "$(uname -m)" == arm64 ]] || { echo "Requires macOS on Apple Silicon"; exit 1; }
action=$(/usr/bin/osascript <<'APPLESCRIPT'
button returned of (display dialog "安装 CraftCloud 到用户的应用程序目录。是否一起安装 FFmpeg？它能生成视频缩略图和音视频预览。已有可用版本会复用，否则从 GitHub 下载约 32 MiB 并校验。\n\nInstall FFmpeg for media previews?" buttons {"取消", "仅安装主程序", "安装并启用 FFmpeg"} default button 2 cancel button 1 with title "CraftCloud")
APPLESCRIPT
) || exit 0
target="$HOME/Applications"
mkdir -p "$target"
app="$target/CraftCloud.app"
if [[ -e "$app" ]]; then
  /usr/bin/osascript -e 'display dialog "CraftCloud 已存在，请先完全退出。替换应用并保留账号数据？" buttons {"取消","替换"} default button 1 cancel button 1 with title "CraftCloud"' || exit 0
fi
work=$(mktemp -d "$target/.craftcloud.XXXXXX")
trap 'if [[ ! -e "$work/previous.app" ]]; then rm -rf "$work"; fi' EXIT
/usr/bin/ditto CraftCloud.app "$work/CraftCloud.app"
if [[ -e "$app" ]]; then mv "$app" "$work/previous.app"; fi
if ! mv "$work/CraftCloud.app" "$app"; then
  if [[ -e "$work/previous.app" ]]; then mv "$work/previous.app" "$app"; fi
  exit 1
fi
if [[ -e "$work/previous.app" ]]; then
  mkdir -p "$HOME/.Trash"
  mv "$work/previous.app" "$HOME/.Trash/CraftCloud-$(basename "$work").app"
fi
message="CraftCloud 已安装。"
if [[ "$action" == "安装并启用 FFmpeg" ]]; then
  echo "正在检测、下载并校验 FFmpeg…"
  if "$app/Contents/MacOS/CraftCloud" --install-ffmpeg; then
    message+=" FFmpeg 已就绪。"
  else
    message+=" FFmpeg 安装失败，可在设置中重试。"
  fi
fi
/usr/bin/osascript -e "display dialog \"$message\" buttons {\"完成\"} default button 1 with title \"CraftCloud\""
