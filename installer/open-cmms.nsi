!include "MUI2.nsh"
!include "nsDialogs.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

Name "Open-CMMS"
OutFile "dist\Open-CMMS-Setup.exe"
Unicode True
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Open-CMMS"
InstallDirRegKey HKCU "Software\Open-CMMS" "InstallDir"

!define MUI_ICON "open_cmms.ico"
!define MUI_UNICON "open_cmms.ico"
!define MUI_ABORTWARNING

InstType "Basic (English Only)"
InstType "Full (All Languages)"

Var DataDir
Var DataDirDialog
Var DataDirInput
Var DataDirBrowseBtn
Var LangList

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
Page custom DataDirPageCreate DataDirPageLeave
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Function .onInit
  StrCpy $DataDir "$DOCUMENTS\Open-CMMS"
  StrCpy $LangList '"en-US"'
FunctionEnd

Function DataDirPageCreate
  !insertmacro MUI_HEADER_TEXT "Data & Imports Folder" "Choose where Open-CMMS stores its SQLite database and Imports\ folder."
  nsDialogs::Create 1018
  Pop $DataDirDialog
  ${If} $DataDirDialog == error
    Abort
  ${EndIf}
  ${NSD_CreateLabel} 0 0 100% 28u "Select the folder for Open-CMMS data and the single Imports\ folder (Assets, Pictures, Floorplans, Manuals):"
  Pop $0
  ${NSD_CreateText} 0 34u 78% 14u "$DataDir"
  Pop $DataDirInput
  ${NSD_CreateBrowseButton} 80% 33u 20% 16u "Browse..."
  Pop $DataDirBrowseBtn
  ${NSD_OnClick} $DataDirBrowseBtn DataDirBrowseClick
  nsDialogs::Show
FunctionEnd

Function DataDirBrowseClick
  nsDialogs::SelectFolderDialog "Select Open-CMMS Data & Imports Folder" "$DataDir"
  Pop $0
  ${If} $0 != error
    StrCpy $DataDir $0
    ${NSD_SetText} $DataDirInput $DataDir
  ${EndIf}
FunctionEnd

Function DataDirPageLeave
  ${NSD_GetText} $DataDirInput $DataDir
  ${If} $DataDir == ""
    StrCpy $DataDir "$INSTDIR\data"
  ${EndIf}
FunctionEnd

Function EscapeJsonPath
  Exch $R0
  Push $R1
  Push $R2
  Push $R3
  StrCpy $R1 ""
  StrLen $R2 $R0
  IntOp $R2 $R2 - 1
  ${For} $R3 0 $R2
    StrCpy $0 $R0 1 $R3
    ${If} $0 == "\"
      StrCpy $R1 "$R1\\"
    ${ElseIf} $0 == '"'
      StrCpy $R1 '$R1\"'
    ${Else}
      StrCpy $R1 "$R1$0"
    ${EndIf}
  ${Next}
  StrCpy $R0 $R1
  Pop $R3
  Pop $R2
  Pop $R1
  Exch $R0
FunctionEnd

Section "Open-CMMS Core Application" SecCore
  SectionIn 1 2 RO
  SetOutPath "$INSTDIR"
  File "dist\stage\cmms.exe"
  File "open_cmms.ico"
  File "dist\stage\Start-Open-CMMS.bat"
  File "dist\stage\README.txt"

  CreateDirectory "$DataDir"
  CreateDirectory "$DataDir\Imports"
  CreateDirectory "$DataDir\Imports\Assets"
  CreateDirectory "$DataDir\Imports\Pictures"
  CreateDirectory "$DataDir\Imports\Floorplans"
  CreateDirectory "$DataDir\Imports\Manuals"

  CreateShortCut "$DESKTOP\Open-CMMS.lnk" "$INSTDIR\Start-Open-CMMS.bat" "" "$INSTDIR\open_cmms.ico" 0
  CreateDirectory "$SMPROGRAMS\Open-CMMS"
  CreateShortCut "$SMPROGRAMS\Open-CMMS\Open-CMMS.lnk" "$INSTDIR\Start-Open-CMMS.bat" "" "$INSTDIR\open_cmms.ico" 0
  CreateShortCut "$SMPROGRAMS\Open-CMMS\Uninstall Open-CMMS.lnk" "$INSTDIR\Uninstall.exe" "" "$INSTDIR\open_cmms.ico" 0

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\Open-CMMS" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Open-CMMS" "DataDir" "$DataDir"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS" "DisplayName" "Open-CMMS"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS" "DisplayIcon" "$INSTDIR\open_cmms.ico"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS" "Publisher" "Open-CMMS"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS" "DisplayVersion" "1.2.4"
SectionEnd

SectionGroup /e "Languages" SecLangGroup
  Section "English (US) [Required]" SecLang_en_US
    SectionIn 1 2 RO
  SectionEnd
  Section "Spanish (Mexico) — es-MX" SecLang_es_MX
    SectionIn 2
    StrCpy $LangList '$LangList,"es-MX"'
  SectionEnd
  Section "French — fr-FR" SecLang_fr_FR
    SectionIn 2
    StrCpy $LangList '$LangList,"fr-FR"'
  SectionEnd
  Section "German — de-DE" SecLang_de_DE
    SectionIn 2
    StrCpy $LangList '$LangList,"de-DE"'
  SectionEnd
  Section "Japanese — ja-JP" SecLang_ja_JP
    SectionIn 2
    StrCpy $LangList '$LangList,"ja-JP"'
  SectionEnd
  Section "Portuguese (Brazil) — pt-BR" SecLang_pt_BR
    SectionIn 2
    StrCpy $LangList '$LangList,"pt-BR"'
  SectionEnd
  Section "Italian — it-IT" SecLang_it_IT
    SectionIn 2
    StrCpy $LangList '$LangList,"it-IT"'
  SectionEnd
  Section "Korean — ko-KR" SecLang_ko_KR
    SectionIn 2
    StrCpy $LangList '$LangList,"ko-KR"'
  SectionEnd
  Section "Chinese (Simplified) — zh-CN" SecLang_zh_CN
    SectionIn 2
    StrCpy $LangList '$LangList,"zh-CN"'
  SectionEnd
  Section "Russian — ru-RU" SecLang_ru_RU
    SectionIn 2
    StrCpy $LangList '$LangList,"ru-RU"'
  SectionEnd
  Section "Arabic — ar-SA" SecLang_ar_SA
    SectionIn 2
    StrCpy $LangList '$LangList,"ar-SA"'
  SectionEnd
  Section "Dutch — nl-NL" SecLang_nl_NL
    SectionIn 2
    StrCpy $LangList '$LangList,"nl-NL"'
  SectionEnd
  Section "Polish — pl-PL" SecLang_pl_PL
    SectionIn 2
    StrCpy $LangList '$LangList,"pl-PL"'
  SectionEnd
  Section "Swedish — sv-SE" SecLang_sv_SE
    SectionIn 2
    StrCpy $LangList '$LangList,"sv-SE"'
  SectionEnd
  Section "Turkish — tr-TR" SecLang_tr_TR
    SectionIn 2
    StrCpy $LangList '$LangList,"tr-TR"'
  SectionEnd
  Section "Vietnamese — vi-VN" SecLang_vi_VN
    SectionIn 2
    StrCpy $LangList '$LangList,"vi-VN"'
  SectionEnd
SectionGroupEnd

Section "-WriteConfig"
  Push "$DataDir"
  Call EscapeJsonPath
  Pop $R0
  Push "$DataDir\Imports"
  Call EscapeJsonPath
  Pop $R1
  FileOpen $4 "$INSTDIR\config.json" w
  FileWrite $4 "{$\r$\n"
  FileWrite $4 '  "data_dir": "'
  FileWrite $4 $R0
  FileWrite $4 '",$\r$\n'
  FileWrite $4 '  "imports_dir": "'
  FileWrite $4 $R1
  FileWrite $4 '",$\r$\n'
  FileWrite $4 '  "enabled_languages": ['
  FileWrite $4 $LangList
  FileWrite $4 '],$\r$\n'
  FileWrite $4 '  "default_language": "en-US"$\r$\n}'
  FileClose $4
SectionEnd

Section "Uninstall"
  Delete "$DESKTOP\Open-CMMS.lnk"
  Delete "$SMPROGRAMS\Open-CMMS\Open-CMMS.lnk"
  Delete "$SMPROGRAMS\Open-CMMS\Uninstall Open-CMMS.lnk"
  RMDir "$SMPROGRAMS\Open-CMMS"
  Delete "$INSTDIR\cmms.exe"
  Delete "$INSTDIR\open_cmms.ico"
  Delete "$INSTDIR\Start-Open-CMMS.bat"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\config.json"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Open-CMMS"
  DeleteRegKey HKCU "Software\Open-CMMS"
SectionEnd
