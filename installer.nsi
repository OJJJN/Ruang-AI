Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "sizes.nsh"
Var Available
!define MUI_ICON "assets\ruang.ico"
!define MUI_UNICON "assets\ruang.ico"
Name "Ruang AI"
OutFile "RuangAI-Setup-0.4.0-beta.5.exe"
InstallDir "$LOCALAPPDATA\Programs\RuangAI"
RequestExecutionLevel user
SetCompressor zlib
ShowInstDetails show
!define MUI_WELCOMEPAGE_TITLE "Ruang AI 0.4.0-beta.5 for Windows"
!define MUI_WELCOMEPAGE_TEXT "Storage check passed. $Available MiB available in your user profile. Setup requires ${REQUIRED_MB} MiB free, including temporary files and reserve.$\r$\n$\r$\nIncludes Python, uv, Hermes, 185 skill guides, Node.js and MCP helpers. Running copies will close.$\r$\n$\r$\nChoose your models after setup. Ollama and model downloads require internet and additional storage."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\RuangAI.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Ruang AI"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

!macro CheckDrive DIR NEED LABEL NAME
 StrCpy $0 "${DIR}"
 System::Call 'kernel32::GetDiskFreeSpaceExW(w r0, *l .r1, p 0, p 0) i.r2'
 StrCmp $2 0 unknown_${NAME}
 System::Int64Op $1 / 1048576
 Pop $3
 IntCmp $3 ${NEED} ok_${NAME} low_${NAME} ok_${NAME}
 low_${NAME}:
 IntOp $4 ${NEED} - $3
 MessageBox MB_OK|MB_ICONSTOP "${LABEL} needs ${NEED} MiB. Only $3 MiB available. Free at least $4 more MiB and retry.$\r$\n$0" /SD IDOK
 SetErrorLevel 112
 Abort
 unknown_${NAME}:
 MessageBox MB_OK|MB_ICONSTOP "Could not check storage at $0. Check drive access and retry." /SD IDOK
 SetErrorLevel 15
 Abort
 ok_${NAME}:
!macroend
Function CheckStorage
 StrCpy $INSTDIR "$LOCALAPPDATA\Programs\RuangAI"
 !insertmacro CheckDrive "$TEMP" 128 "Temporary storage" temp
 !insertmacro CheckDrive "$LOCALAPPDATA" ${REQUIRED_MB} "Ruang AI" app
 StrCpy $Available $3
FunctionEnd
Function .onInit
 ${IfNot} ${RunningX64}
 MessageBox MB_OK|MB_ICONSTOP "Ruang AI requires 64-bit Windows." /SD IDOK
 SetErrorLevel 50
 Abort
 ${EndIf}
 Call CheckStorage
FunctionEnd
Section
 Call CheckStorage
 ; Close a running older instance first: it holds RuangAI.exe and
 ; port 17843, and without this the install can leave the old
 ; binary serving the UI while the registry already says the new
 ; version. Chats, documents and models live outside $INSTDIR.
 nsExec::ExecToLog 'taskkill /IM RuangAI.exe /F'
 Sleep 800
 SetOverwrite on
 SetOutPath "$INSTDIR"
 DetailPrint "Preparing the offline runtime..."
 File /oname=setup-stage.exe "RuangAI.exe"
 SetCompress off
 File "runtime.zip"
 SetCompress auto
 DetailPrint "Setting up Python, uv, Hermes, skills and MCP helpers..."
 nsExec::ExecToLog '"$INSTDIR\setup-stage.exe" --unpack-runtime'
 Pop $0
 Delete "$INSTDIR\runtime.zip"
 StrCmp $0 "0" ready
 Delete "$INSTDIR\setup-stage.exe"
 MessageBox MB_OK|MB_ICONSTOP "Runtime setup failed. Check free space, close running tools and retry." /SD IDOK
 SetErrorLevel 1
 Abort
 ready:
 Delete "$INSTDIR\RuangAI.exe"
 ClearErrors
 Rename "$INSTDIR\setup-stage.exe" "$INSTDIR\RuangAI.exe"
 IfErrors 0 +3
 SetErrorLevel 1
 Abort
 DetailPrint "Creating shortcuts..."
 File "Guide.txt"
 File "ARCHITECTURE.md"
 File "SKILLS.md"
 File "EXTERNAL.md"
 File "Go-LICENSE.txt"
 File "HERMES-LICENSE.txt"
 File "HERMES.md"
 File "PDFJS-LICENSE.txt"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortCut "$DESKTOP\Ruang AI.lnk" "$INSTDIR\RuangAI.exe" "" "$INSTDIR\RuangAI.exe" 0
 CreateShortCut "$SMPROGRAMS\Ruang AI.lnk" "$INSTDIR\RuangAI.exe" "" "$INSTDIR\RuangAI.exe" 0
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayName" "Ruang AI"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayIcon" '"$INSTDIR\RuangAI.exe",0'
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayVersion" "0.4.0-beta.5"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "Uninstall"
 nsExec::ExecToLog 'taskkill /IM RuangAI.exe /F'
 Sleep 800
 Delete "$DESKTOP\Ruang AI.lnk"
 Delete "$SMPROGRAMS\Ruang AI.lnk"
 Delete "$INSTDIR\RuangAI.exe"
 Delete "$INSTDIR\Panduan.txt"
 Delete "$INSTDIR\Guide.txt"
 Delete "$INSTDIR\ARCHITECTURE.md"
 Delete "$INSTDIR\SKILLS.md"
 Delete "$INSTDIR\EXTERNAL.md"
 Delete "$INSTDIR\Go-LICENSE.txt"
 Delete "$INSTDIR\HERMES-LICENSE.txt"
 Delete "$INSTDIR\HERMES.md"
 Delete "$INSTDIR\PDFJS-LICENSE.txt"
 IfFileExists "$INSTDIR\runtime\.ruang-bundle" 0 +2
 RMDir /r "$INSTDIR\runtime"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI"
SectionEnd
