Unicode true
!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!include "Sections.nsh"
!define VERSION "0.1.0"
!define ARP "Software\Microsoft\Windows\CurrentVersion\Uninstall\DeskTV"
!define SHORTCUTS "$SMPROGRAMS\DeskTV"
Name "DeskTV"
OutFile "..\dist\DeskTV-Setup-${VERSION}-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\DeskTV"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 32
ShowInstDetails nevershow
BrandingText "DeskTV   /   ${VERSION}"
ManifestDPIAware true
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "ProductName" "DeskTV"
VIAddVersionKey "FileDescription" "DeskTV Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright (c) 2026 xdavidperryx"
!define MUI_ICON "..\PC.ico"
!define MUI_UNICON "..\TV.ico"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Switch from desk to TV"
!define MUI_WELCOMEPAGE_TEXT "DeskTV saves two Windows display layouts so you can switch with a click, a keyboard shortcut or a controller.$\r$\n$\r$\nSetup installs for your Windows account. New users can identify their screens and save both layouts after installation.$\r$\n$\r$\nExit any running copy of DeskTV before continuing."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION StartDeskTV
!define MUI_FINISHPAGE_RUN_TEXT "Start DeskTV and set up missing display profiles"
!define MUI_FINISHPAGE_TEXT "New here? Keep your TV connected and turn it on. The display wizard will walk you through both layouts.$\r$\n$\r$\nExisting layouts are reused. To change them later, open Display setup from the tray menu."
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

!macro CheckClosed
 checkagain:
 System::Call 'kernel32::OpenMutexW(i 0x100000, i 0, w "Local\DeskTVLive2") p.r0'
 ${If} $0 = 0
  System::Call 'kernel32::OpenMutexW(i 0x100000, i 0, w "Local\DeskTVSwitch3") p.r0'
 ${EndIf}
 ${If} $0 != 0
  System::Call 'kernel32::CloseHandle(p r0)'
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Right-click the DeskTV tray icon and choose Exit DeskTV. Close Display setup and settings windows, then click Retry." /SD IDCANCEL IDRETRY checkagain
  SetErrorLevel 2
  Abort
 ${EndIf}
!macroend

Section "DeskTV and display setup" Main
 SectionIn RO
 !insertmacro CheckClosed
 SetOutPath "$INSTDIR"
 SetOverwrite on
 File "..\DeskTV.exe"
 File "..\Live.exe"
 File "..\PC.exe"
 File "..\TV.exe"
 File "..\Licenses.txt"
 File "..\LICENSE"
 File "..\README.md"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateDirectory "${SHORTCUTS}"
 CreateShortcut "${SHORTCUTS}\DeskTV.lnk" "$INSTDIR\Live.exe"
 CreateShortcut "${SHORTCUTS}\Display setup.lnk" "$INSTDIR\DeskTV.exe" "setup"
 CreateShortcut "${SHORTCUTS}\DeskTV settings.lnk" "$INSTDIR\DeskTV.exe" "settings"
 CreateShortcut "${SHORTCUTS}\Google TV.lnk" "$INSTDIR\DeskTV.exe" "google" "$INSTDIR\TV.exe"
 CreateShortcut "${SHORTCUTS}\Restore desktop.lnk" "$INSTDIR\PC.exe"
 CreateShortcut "${SHORTCUTS}\Switch to TV.lnk" "$INSTDIR\TV.exe"
 CreateShortcut "${SHORTCUTS}\Switch displays.lnk" "$INSTDIR\DeskTV.exe" "toggle"
 CreateShortcut "${SHORTCUTS}\DeskTV guide.lnk" "$SYSDIR\notepad.exe" '"$INSTDIR\README.md"'
 WriteRegStr HKCU "${ARP}" "DisplayName" "DeskTV"
 WriteRegStr HKCU "${ARP}" "DisplayVersion" "${VERSION}"
 WriteRegStr HKCU "${ARP}" "DisplayIcon" "$INSTDIR\DeskTV.exe"
 WriteRegStr HKCU "${ARP}" "InstallLocation" "$INSTDIR"
 WriteRegStr HKCU "${ARP}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
 WriteRegStr HKCU "${ARP}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
 WriteRegDWORD HKCU "${ARP}" "NoModify" 1
 WriteRegDWORD HKCU "${ARP}" "NoRepair" 1
 WriteRegDWORD HKCU "${ARP}" "EstimatedSize" 26000
SectionEnd
Section /o "Start DeskTV when I sign in" Auto
 CreateShortcut "$SMSTARTUP\DeskTV tray.lnk" "$INSTDIR\Live.exe"
SectionEnd
Section /o "Add a desktop display switch" Desktop
 CreateShortcut "$DESKTOP\DeskTV - Switch displays.lnk" "$INSTDIR\DeskTV.exe" "toggle"
SectionEnd
Section "-Apply options"
 ${IfNot} ${SectionIsSelected} ${Auto}
  Delete "$SMSTARTUP\DeskTV tray.lnk"
 ${EndIf}
 ${IfNot} ${SectionIsSelected} ${Desktop}
  Delete "$DESKTOP\DeskTV - Switch displays.lnk"
 ${EndIf}
SectionEnd

Function .onInit
 SetShellVarContext current
 ${IfNot} ${RunningX64}
 ${OrIfNot} ${AtLeastWin10}
  MessageBox MB_OK|MB_ICONSTOP "DeskTV requires 64-bit Windows 10 or 11." /SD IDOK
  Abort
 ${EndIf}
 ${If} ${FileExists} "$SMSTARTUP\DeskTV tray.lnk"
 !insertmacro SelectSection ${Auto}
 ${EndIf}
 ${If} ${FileExists} "$DESKTOP\DeskTV - Switch displays.lnk"
 !insertmacro SelectSection ${Desktop}
 ${EndIf}
FunctionEnd
Function StartDeskTV
 IfFileExists "$LOCALAPPDATA\DeskPlusTV\Desk.json" 0 setup
 IfFileExists "$LOCALAPPDATA\DeskPlusTV\TV.json" 0 setup
 Exec '"$INSTDIR\Live.exe"'
 Return
 setup:
 Exec '"$INSTDIR\DeskTV.exe" setup'
FunctionEnd
!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
 !insertmacro MUI_DESCRIPTION_TEXT ${Main} "Installs DeskTV, the display wizard and Start menu shortcuts for the current user."
 !insertmacro MUI_DESCRIPTION_TEXT ${Auto} "Keep keyboard and controller shortcuts available after signing in."
 !insertmacro MUI_DESCRIPTION_TEXT ${Desktop} "Add a shortcut that switches between the two saved layouts."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
 SetShellVarContext current
 !insertmacro CheckClosed
 Delete "$SMSTARTUP\DeskTV tray.lnk"
 Delete "$DESKTOP\DeskTV - Switch displays.lnk"
 !macro RemoveLink Link
 Delete "${SHORTCUTS}\${Link}.lnk"
 !macroend
 !insertmacro RemoveLink "DeskTV"
 !insertmacro RemoveLink "Display setup"
 !insertmacro RemoveLink "DeskTV settings"
 !insertmacro RemoveLink "Google TV"
 !insertmacro RemoveLink "Restore desktop"
 !insertmacro RemoveLink "Switch to TV"
 !insertmacro RemoveLink "Switch displays"
 !insertmacro RemoveLink "DeskTV guide"
 RMDir "${SHORTCUTS}"
 Delete "$INSTDIR\DeskTV.exe"
 Delete "$INSTDIR\Live.exe"
 Delete "$INSTDIR\PC.exe"
 Delete "$INSTDIR\TV.exe"
 Delete "$INSTDIR\README.md"
 Delete "$INSTDIR\Licenses.txt"
 Delete "$INSTDIR\LICENSE"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${ARP}"
SectionEnd
