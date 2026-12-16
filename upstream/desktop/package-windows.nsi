; package-windows.nsi — Windows NSIS 安装包（T-DESK-03，REQ-12.1）
; 用法：makensis /DVERSION=0.1.0 desktop/package-windows.nsi
; 依赖：NSIS 3+、已构建的 LingGenAI.exe（wails build -platform windows/amd64）

!ifndef VERSION
  !define VERSION "dev"
!endif
!define APP_NAME "LingGenAI"
!define APP_EXE "LingGenAI.exe"
!define PUBLISHER "LingGenAI"
!define BUNDLE_ID "com.linggenai.enterprisekb"

Name "${APP_NAME}"
OutFile "..\\dist\\LingGenAI-${VERSION}-windows-setup.exe"
InstallDir "$PROGRAMFILES64\${APP_NAME}"
RequestExecutionLevel admin

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  File /oname=${APP_EXE} "..\cmd\desktop\build\bin\LingGenAI"
  File "..\.env.lite.example"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${BUNDLE_ID}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${BUNDLE_ID}" "UninstallString" "$INSTDIR\uninstall.exe"
  WriteUninstaller "$INSTDIR\uninstall.exe"
SectionEnd

Section "Uninstall"
  ; 卸载数据目录默认保留（REQ-12.5：由用户选择是否保留数据）
  MessageBox MB_YESNO "是否同时删除数据目录（文档与索引）？选择否则保留。" IDYES deleteData
  Goto skipData
deleteData:
  RMDir /r "$APPDATA\LingGenAI Lite"
skipData:
  Delete "$INSTDIR\*.*"
  RMDir /r "$INSTDIR"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}.lnk"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\${BUNDLE_ID}"
SectionEnd
