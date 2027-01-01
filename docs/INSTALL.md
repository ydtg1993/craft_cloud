# CraftCloud v3.0.0 安装指南

请先从托盘退出正在运行的 CraftCloud。如果正在使用 Python 旧版，请先备份数据。v3 支持只读导入旧版索引，登录会话需要在新版单独建立。使用 Go 开发版且已有账号记录的用户会继续使用原目录。

## Windows x64

运行 `CraftCloud-v3.0.0-windows-x64-setup.exe`，在组件列表中按需勾选 FFmpeg，然后点击安装。默认只为当前用户安装，创建桌面和开始菜单快捷方式。运行环境需要 Microsoft Edge WebView2 Runtime。卸载主程序会保留用户数据和独立安装的预览工具。

## macOS Apple Silicon

解压 zip 并打开其中的文件夹。双击 `Install.command`，选择只安装主程序或一起安装 FFmpeg。应用安装在当前用户的“应用程序”目录。也可以将 `CraftCloud.app` 拖入“应用程序”，打开后在设置中补装。当前未提供 Intel 构建。

## Linux x86-64

解压 tar.gz 后在解压目录运行 `bash install-linux.sh`，按提示选择是否安装 FFmpeg。带有 Zenity 的图形桌面会弹出复选框。终端可用 `--with-ffmpeg` 或 `--without-ffmpeg` 明确选择。也可直接运行 `./craftcloud`。需要 GTK 4、WebKitGTK 6.0、系统钥匙串以及支持所需媒体格式的 GStreamer 插件。安装可选组件时需要 tar 和 xz。

## FFmpeg 与下载校验

- 选择安装会先检查本机的 libx264、MJPEG 和 AAC 编码能力。缺少时从 [Jellyfin FFmpeg 8.1.4-1](https://github.com/jellyfin/jellyfin-ffmpeg/releases/tag/v8.1.4-1) 下载对应系统的独立 GPL 构建，核对长度和 SHA-256，再提取并检测 FFmpeg。安装包本身不包含 FFmpeg。
- Windows 下载约 66 MiB，Linux 约 59 MiB，macOS 约 32 MiB。无需改动系统 PATH。新下载的工具位于用户配置目录的 `CraftCloud-v3/tools`。使用 `CRAFTCLOUD_HOME` 时放在该目录下的 `tools`。
- 跳过或网络失败时可以在 **设置 → 界面与下载 → 音视频预览** 中点击 **安装 FFmpeg**。未安装时仍可以上传、下载和查看图片，视频缩略图和音视频片段需要 FFmpeg，原文件播放取决于系统支持。
- 本次发布的 Windows 安装包未经代码签名，macOS 应用未使用 Developer ID 签名和公证。系统可能提示无法验证发布者。请从[项目发布页](https://github.com/ydtg1993/craft_cloud/releases/tag/v3.0.0)下载并核对同版 SHA256SUMS.txt。Windows 可用 `Get-FileHash`，macOS 使用 `shasum -a 256`，Linux 使用 `sha256sum`。
