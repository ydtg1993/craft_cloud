Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
Name "CraftCloud ${VERSION}"
OutFile "..\release\CraftCloud-v${VERSION}-windows-x64-setup.exe"
InstallDir "$LOCALAPPDATA\Programs\CraftCloud"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 16
ShowInstDetails show
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "CraftCloud"
VIAddVersionKey "FileDescription" "CraftCloud Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "ydtg1993"
!define MUI_ICON "..\bin\CraftCloud.ico"
!define MUI_UNICON "..\bin\CraftCloud.ico"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\CraftCloud.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"

LangString Media ${LANG_ENGLISH} "FFmpeg for media previews (optional, ~66 MiB download)"
LangString Media ${LANG_SIMPCHINESE} "FFmpeg 音视频预览（可选，联网下载约 66 MiB）"
LangString MediaInfo ${LANG_ENGLISH} "Reuse a compatible FFmpeg or download and verify Jellyfin FFmpeg from GitHub for thumbnails and media previews. You can also install it from Settings."
LangString MediaInfo ${LANG_SIMPCHINESE} "生成视频缩略图和音视频预览。优先复用本机兼容版本，否则从 GitHub 下载 Jellyfin FFmpeg 并校验。稍后也可在设置中安装。"
LangString Failure ${LANG_ENGLISH} "CraftCloud is installed. FFmpeg setup failed. Retry now or cancel to install later from Settings."
LangString Failure ${LANG_SIMPCHINESE} "CraftCloud 已安装。FFmpeg 安装失败，可重试，或点取消后在设置中补装。"
LangString Installing ${LANG_ENGLISH} "Checking, downloading and verifying FFmpeg..."
LangString Installing ${LANG_SIMPCHINESE} "正在检测、下载并校验 FFmpeg，请稍候…"

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "CraftCloud requires 64-bit Windows."
    Abort
  ${EndIf}
FunctionEnd

Section "CraftCloud" App
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "..\bin\CraftCloud.exe"
  File "..\LICENSE.txt"
  SetOutPath "$INSTDIR\licenses"
  File "..\docs\licenses\*.txt"
  File "..\bin\Go.txt"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\CraftCloud.lnk" "$INSTDIR\CraftCloud.exe"
  CreateShortcut "$DESKTOP\CraftCloud.lnk" "$INSTDIR\CraftCloud.exe"
  !define ARP "Software\Microsoft\Windows\CurrentVersion\Uninstall\CraftCloud-v3"
  WriteRegStr HKCU "${ARP}" "DisplayName" "CraftCloud"
  WriteRegStr HKCU "${ARP}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${ARP}" "Publisher" "ydtg1993"
  WriteRegStr HKCU "${ARP}" "DisplayIcon" "$INSTDIR\CraftCloud.exe"
  WriteRegStr HKCU "${ARP}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${ARP}" "NoModify" 1
  WriteRegDWORD HKCU "${ARP}" "NoRepair" 1
SectionEnd

Section /o "$(Media)" MediaTool
  AddSize 93000
  attempt:
  DetailPrint "$(Installing)"
  ClearErrors
  ExecWait '"$INSTDIR\CraftCloud.exe" --install-ffmpeg' $0
  IfErrors failed
  StrCmp $0 0 done
  failed:
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(Failure)" /SD IDCANCEL IDRETRY attempt
  done:
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${App} "CraftCloud ${VERSION}"
  !insertmacro MUI_DESCRIPTION_TEXT ${MediaTool} "$(MediaInfo)"
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  Delete "$DESKTOP\CraftCloud.lnk"
  Delete "$SMPROGRAMS\CraftCloud.lnk"
  Delete "$INSTDIR\CraftCloud.exe"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\licenses\Lucide.txt"
  Delete "$INSTDIR\licenses\Space-Grotesk.txt"
  Delete "$INSTDIR\licenses\Vue.txt"
  Delete "$INSTDIR\licenses\resize.txt"
  Delete "$INSTDIR\licenses\winres.txt"
  Delete "$INSTDIR\licenses\Go.txt"
  RMDir "$INSTDIR\licenses"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${ARP}"
SectionEnd
