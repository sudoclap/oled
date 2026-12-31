//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"
)

const (
	wmNull          = 0x0000
	wmRButtonUp     = 0x0205
	wmLButtonDblClk = 0x0203

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	idiApplication = 32512

	mfString       = 0x00000000
	mfGray         = 0x00000001
	mfSeparator    = 0x00000800
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	menuShowStatus = 41001
	menuExitOLED   = 41002

	processSynchronize = 0x00100000
	eventModifyState   = 0x00000002
	waitObject0        = 0x00000000
	waitTimeout        = 0x00000102
	waitAbandoned      = 0x00000080
	waitFailed         = 0xFFFFFFFF
	errorAlreadyExists = 183

	exitWaitTimeoutMs    = 20_000
	readyWaitTimeoutMs   = 5_000
	instanceWindowWaitMs = 5_000
	instanceMutexObject  = `Local\OLED.Controller.Singleton`
)

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GUID             [16]byte
	BalloonIcon      uintptr
}

var (
	shell32 = systemDLL("shell32.dll")

	procShellNotifyIconW         = shell32.NewProc("Shell_NotifyIconW")
	procLoadIconW                = user32.NewProc("LoadIconW")
	procCreatePopupMenu          = user32.NewProc("CreatePopupMenu")
	procAppendMenuW              = user32.NewProc("AppendMenuW")
	procTrackPopupMenu           = user32.NewProc("TrackPopupMenu")
	procDestroyMenu              = user32.NewProc("DestroyMenu")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetCursorPosForMenu      = user32.NewProc("GetCursorPos")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")

	procOpenProcess         = kernel32.NewProc("OpenProcess")
	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	procCloseHandle         = kernel32.NewProc("CloseHandle")
	procCreateEventW        = kernel32.NewProc("CreateEventW")
	procOpenEventW          = kernel32.NewProc("OpenEventW")
	procSetEvent            = kernel32.NewProc("SetEvent")
)

// acquireSingleInstanceMutex serializes application startup across processes.
// The creating thread owns the mutex until releaseInstanceMutex is called.
func acquireSingleInstanceMutex() (bool, error) {
	name, err := syscall.UTF16PtrFromString(instanceMutexObject)
	if err != nil {
		return false, fmt.Errorf("encode the application mutex name: %w", err)
	}
	handle, _, callErr := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if handle == 0 {
		return false, fmt.Errorf("CreateMutexW failed: %w", callErr)
	}
	state.instanceMutex = handle

	if callErr != syscall.Errno(errorAlreadyExists) {
		state.instanceMutexOwned = true
		return true, nil
	}

	result, _, waitErr := procWaitForSingleObject.Call(handle, 0)
	switch uint32(result) {
	case waitObject0, waitAbandoned:
		state.instanceMutexOwned = true
		return true, nil
	case waitTimeout:
		return false, nil
	default:
		closeInstanceMutexHandle()
		return false, fmt.Errorf("WaitForSingleObject on the application mutex failed: %w", waitErr)
	}
}

func releaseInstanceMutex() {
	if state.instanceMutex == 0 {
		return
	}
	if state.instanceMutexOwned {
		procReleaseMutex.Call(state.instanceMutex)
		state.instanceMutexOwned = false
	}
	procCloseHandle.Call(state.instanceMutex)
	state.instanceMutex = 0
}

func closeInstanceMutexHandle() {
	if state.instanceMutex != 0 {
		procCloseHandle.Call(state.instanceMutex)
		state.instanceMutex = 0
		state.instanceMutexOwned = false
	}
}

func waitForControllerWindow() uintptr {
	start := tickNow()
	for tickNow()-start < instanceWindowWaitMs {
		hwnd, _, _ := procFindWindowW.Call(
			uintptr(unsafe.Pointer(classNamePtr)),
			uintptr(unsafe.Pointer(titlePtr)),
		)
		if hwnd != 0 {
			return hwnd
		}
		procSleep.Call(50)
	}
	return 0
}

// activateMonitoringUX makes the running controller visible and explains its lifetime.
func activateMonitoringUX() {
	if state.ready {
		return
	}
	if !addTrayIcon() {
		showError("Could not add the OLED tray icon. OLED will stop instead of running without a visible way to check or exit the application.", nil)
		requestQuit()
		return
	}
	state.ready = true
	updateTrayStatus()
	if state.monitoringPaused || state.session.paused() {
		return
	}

	message := fmt.Sprintf(
		"OLED is running.\n\nDisplay: %s\nIdle timeout: 2 minutes\n\nThe ambient screensaver starts after two minutes without input on the selected display. Activity on other displays does not wake it.\n\nOLED remains available from the system tray. Right-click the OLED icon to view its status or choose Exit OLED.",
		state.target.FriendlyName,
	)
	showInfo(message)
}

func addTrayIcon() bool {
	if state.trayAdded || state.controller == 0 {
		return state.trayAdded
	}
	icon, _, _ := procLoadIconW.Call(0, uintptr(idiApplication))
	if icon == 0 {
		return false
	}

	data := makeNotifyIconData(nifMessage | nifIcon | nifTip)
	data.CallbackMessage = wmAppTray
	data.Icon = icon
	setNotifyTooltip(&data, "OLED - "+currentStatus())
	ok, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(&data)
	if ok == 0 {
		return false
	}
	state.trayAdded = true
	return true
}

func makeNotifyIconData(flags uint32) notifyIconDataW {
	return notifyIconDataW{
		CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:   state.controller,
		UID:    1,
		Flags:  flags,
	}
}

func setNotifyTooltip(data *notifyIconDataW, text string) {
	for i := range data.Tip {
		data.Tip[i] = 0
	}
	encoded, _ := syscall.UTF16FromString(text)
	if len(encoded) > len(data.Tip) {
		encoded = encoded[:len(data.Tip)-1]
	}
	copy(data.Tip[:], encoded)
}

func currentStatus() string {
	return monitoringStatus(state.targetMonitor != 0, state.monitoringPaused || state.session.paused(), state.overlayOn)
}

func updateTrayStatus() {
	if !state.trayAdded {
		return
	}
	data := makeNotifyIconData(nifTip)
	setNotifyTooltip(&data, "OLED - "+currentStatus())
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(&data)
}

func removeTrayIcon() {
	if !state.trayAdded {
		return
	}
	data := makeNotifyIconData(0)
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(&data)
	state.trayAdded = false
}

func showTrayMenu() {
	if !state.trayAdded || state.controller == 0 {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	status := "Status: " + currentStatus()
	appendTrayMenuItem(menu, mfString|mfGray, 0, status)
	appendTrayMenuItem(menu, mfString|mfGray, 0, "Display: "+state.target.FriendlyName)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendTrayMenuItem(menu, mfString, menuShowStatus, "Show status")
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendTrayMenuItem(menu, mfString, menuExitOLED, "Exit OLED")

	var cursor point
	if ok, _, _ := procGetCursorPosForMenu.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	procSetForegroundWindow.Call(state.controller)
	selected, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd,
		uintptr(int64(cursor.X)),
		uintptr(int64(cursor.Y)),
		0,
		state.controller,
		0,
	)
	procPostMessageW.Call(state.controller, wmNull, 0, 0)

	switch uint32(selected) {
	case menuShowStatus:
		showStatusDialog()
	case menuExitOLED:
		requestExitFromTray()
	}
}

func appendTrayMenuItem(menu uintptr, flags uint32, id uintptr, label string) {
	text, _ := syscall.UTF16PtrFromString(label)
	procAppendMenuW.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
}

func showStatusDialog() {
	status := currentStatus()
	if state.monitoringPaused && state.targetMonitor != 0 {
		status += ". Restart OLED to retry."
	}
	message := fmt.Sprintf(
		"OLED is running.\n\nStatus: %s\nDisplay: %s\nIdle timeout: 2 minutes\n\nActivity on other displays does not wake the selected OLED display.\n\nTo stop OLED, right-click the tray icon and choose Exit OLED, or run OLED-m1-idler.exe again.",
		status,
		state.target.FriendlyName,
	)
	showInfo(message)
}

func requestExitFromTray() {
	question := "Exit OLED?\n\nThis stops display monitoring, closes the screensaver overlay, removes the tray icon, and releases the input hooks and timers. Your selected display preference will be kept."
	text, _ := syscall.UTF16PtrFromString(question)
	caption, _ := syscall.UTF16PtrFromString("Exit OLED")
	result, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), mbYesNo|mbDefaultNo|mbIconQuestion|mbSetForeground)
	runtime.KeepAlive(text)
	runtime.KeepAlive(caption)
	if result != idYes {
		return
	}
	beginExit()
	if err := startExitConfirmationHelper(); err != nil {
		showError("OLED will close after this message. The exit could not be independently verified.", err)
	}
	requestQuit()
}

// startExitConfirmationHelper launches a temporary process that waits for this controller to exit.
// The helper opens a process handle before the controller is asked to close.
func startExitConfirmationHelper() error {
	pid := uint32(os.Getpid())
	eventName := exitReadyEventName(pid)
	eventNamePtr, err := syscall.UTF16PtrFromString(eventName)
	if err != nil {
		return err
	}
	event, _, callErr := procCreateEventW.Call(0, 1, 0, uintptr(unsafe.Pointer(eventNamePtr)))
	runtime.KeepAlive(eventNamePtr)
	if event == 0 {
		return callErr
	}
	defer procCloseHandle.Call(event)

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	command := exec.Command(executable, "--confirm-exit", strconv.FormatUint(uint64(pid), 10))
	if err := command.Start(); err != nil {
		return err
	}
	_ = command.Process.Release()

	ready, _, waitErr := procWaitForSingleObject.Call(event, readyWaitTimeoutMs)
	if ready == waitTimeout {
		return fmt.Errorf("confirmation helper timed out")
	}
	if ready != waitObject0 {
		return waitErr
	}
	return nil
}

func exitReadyEventName(pid uint32) string {
	return fmt.Sprintf(`Local\OLED.ExitReady.%d`, pid)
}

// runExitConfirmationHelper shows success only after the controller process handle is signaled.
func runExitConfirmationHelper(pid uint32) {
	process, _, openErr := procOpenProcess.Call(processSynchronize, 0, uintptr(pid))
	if process == 0 {
		showError("Could not open the OLED controller process. Its shutdown cannot be verified, so no success confirmation will be shown.", openErr)
		return
	}
	defer procCloseHandle.Call(process)

	eventName, _ := syscall.UTF16PtrFromString(exitReadyEventName(pid))
	event, _, eventErr := procOpenEventW.Call(eventModifyState, 0, uintptr(unsafe.Pointer(eventName)))
	runtime.KeepAlive(eventName)
	if event == 0 {
		showError("Could not connect to the OLED exit confirmation event. The shutdown request was not confirmed.", eventErr)
		return
	}
	if signaled, _, signalErr := procSetEvent.Call(event); signaled == 0 {
		procCloseHandle.Call(event)
		showError("Could not signal the OLED exit controller. The shutdown request was not confirmed.", signalErr)
		return
	}
	procCloseHandle.Call(event)

	waitResult, _, waitErr := procWaitForSingleObject.Call(process, exitWaitTimeoutMs)
	if waitResult != waitObject0 {
		if waitResult == waitTimeout {
			showError("OLED did not exit within the verification period. It may still be running. No success confirmation was shown.", nil)
		} else {
			showError("Windows could not verify that the OLED process exited. No success confirmation was shown.", waitErr)
		}
		return
	}

	showExitConfirmation()
}

// handleExistingInstance is used by a second launch. It waits for the first process to exit.
func handleExistingInstance(hwnd uintptr) {
	question := "OLED is already running.\n\nDo you want to exit the running instance?\n\nChoose No to leave OLED running."
	questionText, _ := syscall.UTF16PtrFromString(question)
	caption, _ := syscall.UTF16PtrFromString("OLED is already running")
	answer, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(questionText)), uintptr(unsafe.Pointer(caption)), mbYesNo|mbDefaultNo|mbIconQuestion|mbSetForeground)
	runtime.KeepAlive(questionText)
	runtime.KeepAlive(caption)
	if answer != idYes {
		showInfo("OLED is still running. No changes were made.")
		return
	}

	var pid uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		showError("Could not identify the running OLED process. No shutdown was attempted.", nil)
		return
	}

	process, _, openErr := procOpenProcess.Call(processSynchronize, 0, uintptr(pid))
	if process == 0 {
		showError("Could not verify the running OLED process. No shutdown was attempted.", openErr)
		return
	}
	defer procCloseHandle.Call(process)

	if posted, _, postErr := procPostMessageW.Call(hwnd, wmClose, 0, 0); posted == 0 {
		showError("Could not send the shutdown request to OLED. No success confirmation will be shown.", postErr)
		return
	}

	waitResult, _, waitErr := procWaitForSingleObject.Call(process, exitWaitTimeoutMs)
	if waitResult != waitObject0 {
		if waitResult == waitTimeout {
			showError("OLED did not exit within the verification period. It may still be running. No success confirmation was shown.", nil)
		} else {
			showError("Windows could not verify that OLED exited. No success confirmation was shown.", waitErr)
		}
		return
	}
	showExitConfirmation()
}

func unregisterRawInput() {
	if !state.rawInputReady {
		return
	}
	const ridevRemove = 0x00000001
	devices := [2]rawInputDevice{
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageMouse, Flags: ridevRemove, Target: 0},
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageKeyboard, Flags: ridevRemove, Target: 0},
	}
	procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&devices[0])),
		uintptr(len(devices)),
		unsafe.Sizeof(devices[0]),
	)
	runtime.KeepAlive(&devices)
	state.rawInputReady = false
}

// The requester has no other windows. A thread timer runs inside the native
// dialog loop, so the confirmation never requires a background worker.
func showExitConfirmation() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	timer, _, _ := procSetTimer.Call(0, 0, 4000, closeNoticeCallback)
	if timer == 0 {
		showInfo("OLED monitoring has stopped. Click OK to close this notice.")
		return
	}
	defer procKillTimer.Call(0, timer)
	showInfo("OLED monitoring has stopped.\n\nThis notice closes automatically in four seconds.")
}

var (
	procEnumThreadWindows  = user32.NewProc("EnumThreadWindows")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
	procGetClassName       = user32.NewProc("GetClassNameW")
	closeDialogCallback    = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var name [16]uint16
		procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		if syscall.UTF16ToString(name[:]) == "#32770" {
			procPostMessageW.Call(hwnd, wmClose, 0, 0)
			return 0
		}
		return 1
	})
	closeNoticeCallback = syscall.NewCallback(func(_ uintptr, _ uint32, _ uintptr, _ uint32) uintptr {
		thread, _, _ := procGetCurrentThreadID.Call()
		procEnumThreadWindows.Call(thread, closeDialogCallback, 0)
		return 0
	})
)

func showInfo(message string) {
	text, _ := syscall.UTF16PtrFromString(message)
	caption, _ := syscall.UTF16PtrFromString("OLED")
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), mbOK|mbIconInfo|mbSetForeground)
	runtime.KeepAlive(text)
	runtime.KeepAlive(caption)
}
