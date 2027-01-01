//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	waitObject0   = 0x00000000
	waitTimeout   = 0x00000102
	waitAbandoned = 0x00000080

	errorAlreadyExists = 183

	instanceWindowWaitMs = 5_000
	instanceMutexObject  = `Local\` + instanceID + ".Controller.Singleton"
)

var (
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")

	procWaitForSingleObject = kernel32.NewProc("WaitForSingleObject")
	procCloseHandle         = kernel32.NewProc("CloseHandle")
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

// A second launch sends a status request only, then returns immediately.
func handleExistingInstance(hwnd uintptr) {
	if posted, _, err := procPostMessageW.Call(hwnd, wmAppStatus, 0, 0); posted == 0 {
		showError("Could not reach the running copy of OLED Comet. Check its tray icon.", err)
	}
}

// Only a failed resource cleanup needs a warning after the controller stops.
func showTimedNotice(message string) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	timer, _, _ := procSetTimer.Call(0, 0, 4000, closeNoticeCallback)
	if timer == 0 {
		showInfo(message + " Click OK to close this notice.")
		return
	}
	defer procKillTimer.Call(0, timer)
	showInfo(message + "\n\nThis notice closes automatically in four seconds.")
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
