!macro STOP_ENGINE
  nsExec::Exec 'taskkill /F /IM syncyd.exe'
  Pop $0
  Sleep 500
!macroend

!macro NSIS_HOOK_PREINSTALL
  !insertmacro STOP_ENGINE
!macroend

!macro NSIS_HOOK_PREUNINSTALL
  !insertmacro STOP_ENGINE
!macroend
