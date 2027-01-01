## CraftCloud v3.0.0

本次使用 Go、Wails v3、Vue 3 和 gotd/td 重写了桌面客户端，提供 Windows、macOS 和 Linux 三个平台的下载。

| 平台 | 文件 | 安装方式 |
| --- | --- | --- |
| Windows x64 | `CraftCloud-v3.0.0-windows-x64-setup.exe` | 运行安装向导，按需勾选 FFmpeg |
| macOS Apple Silicon | `CraftCloud-v3.0.0-macos-arm64.zip` | 解压后打开 `Install.command`，或手动复制 `CraftCloud.app` |
| Linux x86-64 | `CraftCloud-v3.0.0-linux-x64.tar.gz` | 解压后运行 `bash install-linux.sh` 或 `./craftcloud` |

### 新功能

- 扫描已加入的 Telegram 频道和群组，选取会话加入“我的文件”，分批找回历史附件。
- 支持多选、递归删除确认、任务队列、文件描述和精确到秒的搜索。上传间隔至少 10 秒，消息删除间隔至少 3 秒。收到 Telegram 限流通知会暂停。
- 在文件夹属性中管理托盘同步、手动扫描与镜像删除。手动上传可以选择忽略目录层级，仍会发往当前目录所属会话。
- 明暗主题、六种语言。可选安装 FFmpeg，用于视频缩略图和音视频预览。会先复用兼容版本，否则从 [Jellyfin FFmpeg](https://github.com/jellyfin/jellyfin-ffmpeg/releases/tag/v8.1.4-1) 下载并校验。跳过后可在“设置 → 界面与下载”中补装。

### 升级与验证

更新前请完全退出旧版并备份数据。Python 版用户需要使用自己的 API ID 和 API Hash 扫码登录，再从设置页导入旧数据库。旧库以只读方式打开。此前使用 Go 开发版的用户可继续使用原账号目录。

82 项 Go 测试通过。Linux 已验证安装选项、图片与音视频预览、文件操作和同步。Windows 和 macOS 完成交叉编译与解包检查，未在对应系统实机安装。Windows 安装包未签名，macOS 未经 Developer ID 签名或公证。Windows 需要 WebView2，Linux 需要 GTK 4 和 WebKitGTK 6.0。

请使用随附的 `SHA256SUMS.txt` 核对下载文件。[安装说明](https://github.com/ydtg1993/craft_cloud/blob/v3.0.0/docs/INSTALL.md) · [使用指南](https://github.com/ydtg1993/craft_cloud/blob/v3.0.0/README.md)
