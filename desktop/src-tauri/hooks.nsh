!macro NSIS_HOOK_PREINSTALL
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
  RMDir "$INSTDIR\state"
!macroend
