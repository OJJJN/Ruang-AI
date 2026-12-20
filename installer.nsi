Unicode true
!include "MUI2.nsh"
!define MUI_ICON "assets\ruang.ico"
!define MUI_UNICON "assets\ruang.ico"
Name "Ruang AI"
OutFile "RuangAI-Setup-0.3.0-beta.1.exe"
InstallDir "$LOCALAPPDATA\Programs\RuangAI"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!define MUI_WELCOMEPAGE_TITLE "Ruang AI 0.3.0-beta.1 untuk Windows"
!define MUI_WELCOMEPAGE_TEXT "Asisten lokal untuk riset, coding, dan obrolan.$\r$\n$\r$\nAplikasi akan dipasang untuk pengguna ini. Pilihan di akhir instalasi akan memasang Ollama lewat WinGet, menerima ketentuan paket, dan mengunduh lima model lewat internet. Sediakan 25–30 GB ruang kosong.$\r$\n$\r$\nJika memperbarui aplikasi, pilih Keluar di Ruang AI terlebih dahulu."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\RuangAI.exe"
!define MUI_FINISHPAGE_RUN_PARAMETERS "--setup"
!define MUI_FINISHPAGE_RUN_TEXT "Buka Ruang AI dan siapkan lima model"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Indonesian"
Section
 SetOutPath "$INSTDIR"
 File "RuangAI.exe"
 File "Panduan.txt"
 File "Go-LICENSE.txt"
 File "HERMES-LICENSE.txt"
 File "HERMES.md"
 File "PDFJS-LICENSE.txt"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortCut "$DESKTOP\Ruang AI.lnk" "$INSTDIR\RuangAI.exe" "" "$INSTDIR\RuangAI.exe" 0
 CreateShortCut "$SMPROGRAMS\Ruang AI.lnk" "$INSTDIR\RuangAI.exe" "" "$INSTDIR\RuangAI.exe" 0
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayName" "Ruang AI"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayIcon" '"$INSTDIR\RuangAI.exe",0'
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "DisplayVersion" "0.3.0-beta.1"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "Uninstall"
 Delete "$DESKTOP\Ruang AI.lnk"
 Delete "$SMPROGRAMS\Ruang AI.lnk"
 Delete "$INSTDIR\RuangAI.exe"
 Delete "$INSTDIR\Panduan.txt"
 Delete "$INSTDIR\Go-LICENSE.txt"
 Delete "$INSTDIR\HERMES-LICENSE.txt"
 Delete "$INSTDIR\HERMES.md"
 Delete "$INSTDIR\PDFJS-LICENSE.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\RuangAI"
SectionEnd
