package main

// Win32 declarations shared by the controller and its windows.
const (
	appName             = "OLED"
	windowClass         = "SUDOCLAP.OLED.Controller.1"
	windowTitle         = "OLED - Background Controller"
	identifyWindowTitle = "OLED - Display Identification"

	idleThresholdMs     uint64 = 120_000
	checkIntervalMs     uint32 = 1_000
	animationIntervalMs uint32 = 66 // approximately 15 FPS

	wmClose         = 0x0010
	wmDestroy       = 0x0002
	wmTimer         = 0x0113
	wmPaint         = 0x000F
	wmInput         = 0x00FF
	wmDisplayChange = 0x007E
	wmSetCursor     = 0x0020
	wmCommand       = 0x0111
	wmEraseBkgnd    = 0x0014

	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	swShowNoActivate = 4
	swHide           = 0
	hwndTopmost      = ^uintptr(0)
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040

	rawInputTypeMouse     = 0
	rawInputTypeKeyboard  = 1
	rawInputDevicePage    = 0x01
	rawInputUsageMouse    = 0x02
	rawInputUsageKeyboard = 0x06
	rawInputSink          = 0x00000100
	ridInput              = 0x10000003

	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105

	wmAppDismissOverlay = 0x8001
	wmAppReleaseHook    = 0x8002
	wmAppTray           = 0x8014
	whKeyboardLL        = 13

	idcArrow = 32512

	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbIconInfo      = 0x00000040
	mbIconQuestion  = 0x00000020
	mbTopmost       = 0x40000
	mbDefaultNo     = 0x100
	mbYesNo         = 0x00000004
	mbSetForeground = 0x00010000
	idYes           = 6

	timerController  = 1
	timerAnimation   = 2
	timerIdentify    = 3
	timerTrayRestore = 4
	identifyDuration = 1_800

	dtCenter     = 0x00000001
	dtVCenter    = 0x00000004
	dtWordBreak  = 0x00000010
	transparent  = 1
	stockDCBrush = 18
	stockDCPen   = 19
	csHRedraw    = 0x0002
	csVRedraw    = 0x0001
)

type monitorInfoEx struct {
	CbSize  uint32
	Monitor rect
	Work    rect
	Flags   uint32
	Device  [32]uint16
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	CbSize     uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  uintptr
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

var (
	user32 = systemDLL("user32.dll")
	gdi32  = systemDLL("gdi32.dll")

	procSetThreadDpiAwarenessContext = user32.NewProc("SetThreadDpiAwarenessContext")
	procFindWindowW                  = user32.NewProc("FindWindowW")
	procPostMessageW                 = user32.NewProc("PostMessageW")
	procRegisterClassExW             = user32.NewProc("RegisterClassExW")
	procCreateWindowExW              = user32.NewProc("CreateWindowExW")
	procDefWindowProcW               = user32.NewProc("DefWindowProcW")
	procGetMessageW                  = user32.NewProc("GetMessageW")
	procTranslateMessage             = user32.NewProc("TranslateMessage")
	procDispatchMessageW             = user32.NewProc("DispatchMessageW")
	procGetModuleHandleW             = kernel32.NewProc("GetModuleHandleW")
	procGetTickCount64               = kernel32.NewProc("GetTickCount64")
	procLoadCursorW                  = user32.NewProc("LoadCursorW")
	procCreateSolidBrush             = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject                 = gdi32.NewProc("DeleteObject")
	procSetTimer                     = user32.NewProc("SetTimer")
	procKillTimer                    = user32.NewProc("KillTimer")
	procSetWindowPos                 = user32.NewProc("SetWindowPos")
	procShowWindow                   = user32.NewProc("ShowWindow")
	procBeginPaint                   = user32.NewProc("BeginPaint")
	procEndPaint                     = user32.NewProc("EndPaint")
	procMessageBoxW                  = user32.NewProc("MessageBoxW")
	procSetWindowsHookExW            = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx          = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx               = user32.NewProc("CallNextHookEx")
	procGetWindowRect                = user32.NewProc("GetWindowRect")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procFillRect                     = user32.NewProc("FillRect")
	procGetClientRect                = user32.NewProc("GetClientRect")
	procDestroyWindow                = user32.NewProc("DestroyWindow")
	procPostQuitMessage              = user32.NewProc("PostQuitMessage")
	procRegisterRawInputDevices      = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData              = user32.NewProc("GetRawInputData")
	procGetCursorPos                 = user32.NewProc("GetCursorPos")
	procGetCursor                    = user32.NewProc("GetCursor")
	procSetCursor                    = user32.NewProc("SetCursor")
	procEnumDisplayMonitors          = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW              = user32.NewProc("GetMonitorInfoW")
	procInvalidateRect               = user32.NewProc("InvalidateRect")
	procGetStockObject               = gdi32.NewProc("GetStockObject")
	procSelectObject                 = gdi32.NewProc("SelectObject")
	procSetDCBrushColor              = gdi32.NewProc("SetDCBrushColor")
	procSetDCPenColor                = gdi32.NewProc("SetDCPenColor")
	procEllipse                      = gdi32.NewProc("Ellipse")
	procMoveToEx                     = gdi32.NewProc("MoveToEx")
	procLineTo                       = gdi32.NewProc("LineTo")
	procSetTextColor                 = gdi32.NewProc("SetTextColor")
	procSetBkMode                    = gdi32.NewProc("SetBkMode")
	procDrawTextW                    = user32.NewProc("DrawTextW")
	procRegisterWindowMessageW       = user32.NewProc("RegisterWindowMessageW")
	procCreateMutexW                 = kernel32.NewProc("CreateMutexW")
	procReleaseMutex                 = kernel32.NewProc("ReleaseMutex")
	procSleep                        = kernel32.NewProc("Sleep")
)
