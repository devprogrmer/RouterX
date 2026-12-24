; A managed install must go through the elevated Native coordinator. Match
; the short-lived dispatch value in Program Files, never an env flag alone.
!macro RX_REQUIRE_COORDINATOR
  IfFileExists "$PROGRAMFILES64\RouterX.Native\managed" 0 rx_unmanaged
  Push $0
  Push $1
  Push $2
  ReadEnvStr $0 "ROUTERX_NATIVE_DISPATCH"
  StrCmp $0 "" rx_refuse
  ClearErrors
  FileOpen $1 "$PROGRAMFILES64\RouterX.Native\dispatch" r
  IfErrors rx_refuse
  FileRead $1 $2
  FileClose $1
  StrCmpS $0 $2 rx_authorized
  rx_refuse:
    SetErrorLevel 1
    Abort
  rx_authorized:
  Pop $2
  Pop $1
  Pop $0
  rx_unmanaged:
!macroend

!macro NSIS_HOOK_PREINSTALL
  !insertmacro RX_REQUIRE_COORDINATOR
  StrCmp "$INSTDIR" "$PROGRAMFILES64\RouterX" +3
    SetErrorLevel 1
    Abort
  System::Call 'kernel32::GetFileAttributesW(w "$INSTDIR") i .r0'
  IntCmp $0 -1 rx_fresh
  IntOp $0 $0 & 0x400
  IntCmp $0 0 +3
    SetErrorLevel 1
    Abort
  IfFileExists "$INSTDIR\routerx.exe" 0 rx_fresh
  ClearErrors
  ExecWait '"$INSTDIR\routerx.exe" --pause-service' $0
  IfErrors 0 +3
    SetErrorLevel 1
    Abort
  StrCmp $0 0 rx_fresh
    SetErrorLevel 1
    Abort
  rx_fresh:
!macroend

!macro NSIS_HOOK_POSTINSTALL
  ClearErrors
  ExecWait '"$INSTDIR\routerx.exe" --register-service' $0
  IfErrors 0 +3
    SetErrorLevel 1
    Abort
  StrCmp $0 0 +3
    SetErrorLevel 1
    Abort
!macroend

!macro NSIS_HOOK_PREUNINSTALL
  !insertmacro RX_REQUIRE_COORDINATOR
  ClearErrors
  ExecWait '"$INSTDIR\routerx.exe" --remove-service' $0
  IfErrors 0 +3
    SetErrorLevel 1
    Abort
  StrCmp $0 0 +3
    SetErrorLevel 1
    Abort
!macroend

!macro NSIS_HOOK_POSTUNINSTALL
  ; Only remove the invoking user's exact RouterX command on a full uninstall.
  ${If} $UpdateMode <> 1
    ReadRegStr $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "RouterX Desktop"
    StrCmp $0 '"$INSTDIR\routerx.exe"' 0 +2
    DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "RouterX Desktop"
  ${EndIf}
  RMDir "$INSTDIR\state"
!macroend
