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
	instanceMutexObject  = `Local\` + instanceID + ".Controller.Singleton"
)

var (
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

func requestExitFromTray() {
	question := "Exit OLED Comet?\n\nThis stops display monitoring, closes the screensaver overlay, removes the tray icon, and releases the input hooks and timers. Your selected display preference will be kept."
	if !confirmExit(question) {
		return
	}
	beginExit()
	if err := startExitConfirmationHelper(); err != nil {
		showError("OLED Comet will close after this message. The exit could not be independently verified.", err)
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
	return fmt.Sprintf(`Local\`+instanceID+".ExitReady.%d", pid)
}

// runExitConfirmationHelper shows success only after the controller process handle is signaled.
func runExitConfirmationHelper(pid uint32) {
	process, _, openErr := procOpenProcess.Call(processSynchronize, 0, uintptr(pid))
	if process == 0 {
		showError("Could not open the OLED Comet controller process. Its shutdown cannot be verified, so no success confirmation will be shown.", openErr)
		return
	}
	defer procCloseHandle.Call(process)

	eventName, _ := syscall.UTF16PtrFromString(exitReadyEventName(pid))
	event, _, eventErr := procOpenEventW.Call(eventModifyState, 0, uintptr(unsafe.Pointer(eventName)))
	runtime.KeepAlive(eventName)
	if event == 0 {
		showError("Could not connect to the OLED Comet exit confirmation event. The shutdown request was not confirmed.", eventErr)
		return
	}
	if signaled, _, signalErr := procSetEvent.Call(event); signaled == 0 {
		procCloseHandle.Call(event)
		showError("Could not signal the OLED Comet exit controller. The shutdown request was not confirmed.", signalErr)
		return
	}
	procCloseHandle.Call(event)

	verifyExit(process)
}

// handleExistingInstance is used by a second launch. It waits for the first process to exit.
func handleExistingInstance(hwnd uintptr) {
	question := "OLED Comet is already running.\n\nDo you want to exit the running instance?\n\nChoose No to leave OLED Comet running."
	if !confirmExit(question) {
		showInfo("OLED Comet is still running. No changes were made.")
		return
	}

	var pid uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		showError("Could not identify the running OLED Comet process. No shutdown was attempted.", nil)
		return
	}

	process, _, openErr := procOpenProcess.Call(processSynchronize, 0, uintptr(pid))
	if process == 0 {
		showError("Could not verify the running OLED Comet process. No shutdown was attempted.", openErr)
		return
	}
	defer procCloseHandle.Call(process)

	if posted, _, postErr := procPostMessageW.Call(hwnd, wmClose, 0, 0); posted == 0 {
		showError("Could not send the shutdown request to OLED Comet. No success confirmation will be shown.", postErr)
		return
	}

	verifyExit(process)
}

func confirmExit(question string) bool {
	return showDialog("Exit "+appName, question, mbYesNo|mbDefaultNo|mbIconQuestion|mbSetForeground|mbTopmost) == idYes
}

// Both exit paths confirm success only after the same Windows wait.
func verifyExit(process uintptr) {
	waitResult, _, waitErr := procWaitForSingleObject.Call(process, exitWaitTimeoutMs)
	if waitResult != waitObject0 {
		if waitResult == waitTimeout {
			showError("OLED Comet did not exit within the verification period. It may still be running. No success confirmation was shown.", nil)
		} else {
			showError("Windows could not verify that OLED Comet exited. No success confirmation was shown.", waitErr)
		}
		return
	}
	showExitConfirmation()
}

// The requester has no other windows. A thread timer runs inside the native
// dialog loop, so the confirmation never requires a background worker.
func showExitConfirmation() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	timer, _, _ := procSetTimer.Call(0, 0, 4000, closeNoticeCallback)
	if timer == 0 {
		showInfo("OLED Comet monitoring has stopped. Click OK to close this notice.")
		return
	}
	defer procKillTimer.Call(0, timer)
	showInfo("OLED Comet monitoring has stopped.\n\nThis notice closes automatically in four seconds.")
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
	showDialog(appName, message, mbOK|mbIconInfo|mbSetForeground)
}

func showDialog(title, message string, flags uintptr) uintptr {
	text, _ := syscall.UTF16PtrFromString(message)
	caption, _ := syscall.UTF16PtrFromString(title)
	answer, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), flags)
	runtime.KeepAlive(text)
	runtime.KeepAlive(caption)
	return answer
}
