; MinID 下載器 NSIS 安裝腳本
; 需要安裝 NSIS: https://nsis.sourceforge.io/

!include "MUI2.nsh"

; 基本資訊
Name "MinID 下載器"
OutFile "minid-setup.exe"
InstallDir "$PROGRAMFILES\MinID"
InstallDirRegKey HKLM "Software\MinID" "InstallDir"

; 請求管理員權限
RequestExecutionLevel admin

; 安裝頁面
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "LICENSE.txt"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

; 解除安裝頁面
!insertmacro MUI_UNPAGE_WELCOME
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

; 語言
!insertmacro MUI_LANGUAGE "TradChinese"
!insertmacro MUI_LANGUAGE "English"

; 組件頁面文字
LangString DESC_SecCLI ${LANG_TRADCHINESE} "命令列版本，無圖形介面"
LangString DESC_SecCLI ${LANG_ENGLISH} "Command line version, no GUI"
LangString DESC_SecServer ${LANG_TRADCHINESE} "圖形介面版本，支援 Web UI"
LangString DESC_SecServer ${LANG_ENGLISH} "Graphical version with Web UI"
LangString DESC_SecDesktop ${LANG_TRADCHINESE} "建立桌面捷徑"
LangString DESC_SecDesktop ${LANG_ENGLISH} "Create desktop shortcut"
LangString DESC_SecStartMenu ${LANG_TRADCHINESE} "建立開始功能表捷徑"
LangString DESC_SecStartMenu ${LANG_ENGLISH} "Create Start Menu shortcuts"

Section "命令列版本 (CLI)" SecCLI
  SetOutPath "$INSTDIR\cli"
  File "minid-cli.exe"
SectionEnd

Section "圖形介面版本 (Server)" SecServer
  SetOutPath "$INSTDIR\server"
  File "minid-server.exe"
SectionEnd

Section "桌面捷徑" SecDesktop
  CreateShortCut "$DESKTOP\MinID 下載器.lnk" "$INSTDIR\server\minid-server.exe"
SectionEnd

Section "開始功能表捷徑" SecStartMenu
  CreateDirectory "$SMPROGRAMS\MinID"
  CreateShortcut "$SMPROGRAMS\MinID\MinID 下載器.lnk" "$INSTDIR\server\minid-server.exe"
  CreateShortcut "$SMPROGRAMS\MinID\MinID CLI.lnk" "$INSTDIR\cli\minid-cli.exe"
  CreateShortcut "$SMPROGRAMS\MinID\解除安裝.lnk" "$INSTDIR\uninstall.exe"
SectionEnd

Section "-Post"
  ; 安裝說明檔案
  SetOutPath "$INSTDIR"
  File "README.txt"
  
  ; 建立解除安裝程式
  WriteUninstaller "$INSTDIR\uninstall.exe"
  
  ; 寫入登錄檔
  WriteRegStr HKLM "Software\MinID" "InstallDir" "$INSTDIR"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MinID" "DisplayName" "MinID 下載器"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MinID" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MinID" "DisplayIcon" '"$INSTDIR\server\minid-server.exe"'
SectionEnd

Section "Uninstall"
  ; 移除檔案
  Delete "$INSTDIR\server\minid-server.exe"
  Delete "$INSTDIR\cli\minid-cli.exe"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\LICENSE.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR\server"
  RMDir "$INSTDIR\cli"
  RMDir "$INSTDIR"
  
  ; 移除捷徑
  Delete "$SMPROGRAMS\MinID\MinID 下載器.lnk"
  Delete "$SMPROGRAMS\MinID\MinID CLI.lnk"
  Delete "$SMPROGRAMS\MinID\解除安裝.lnk"
  RMDir "$SMPROGRAMS\MinID"
  Delete "$DESKTOP\MinID 下載器.lnk"
  
  ; 移除登錄檔
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\MinID"
  DeleteRegKey HKLM "Software\MinID"
SectionEnd

Function .onInit
  ; 預設選取所有元件
  SectionSetFlags ${SecCLI} ${SF_SELECTED}
  SectionSetFlags ${SecServer} ${SF_SELECTED}
  SectionSetFlags ${SecDesktop} ${SF_SELECTED}
  SectionSetFlags ${SecStartMenu} ${SF_SELECTED}
FunctionEnd

Function .onSelChange
  ; 如果選取了捷徑，確保對應的程式已選取
  SectionGetFlags ${SecDesktop} $0
  IntCmp $0 ${SF_SELECTED} 0 +2 +2
    SectionGetFlags ${SecServer} $1
    IntCmp $1 ${SF_SELECTED} +2 0 +2
      SectionSetFlags ${SecServer} ${SF_SELECTED}
  
  SectionGetFlags ${SecStartMenu} $0
  IntCmp $0 ${SF_SELECTED} 0 +2 +2
    SectionGetFlags ${SecServer} $1
    IntCmp $1 ${SF_SELECTED} +2 0 +2
      SectionSetFlags ${SecServer} ${SF_SELECTED}
FunctionEnd

Function un.onInit
  MessageBox MB_YESNO "確定要解除安裝 MinID 下載器嗎？" IDYES +2
    Abort
FunctionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecCLI} $(DESC_SecCLI)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecServer} $(DESC_SecServer)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} $(DESC_SecDesktop)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecStartMenu} $(DESC_SecStartMenu)
!insertmacro MUI_FUNCTION_DESCRIPTION_END
