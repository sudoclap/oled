package main

import (
	"syscall"
	"unsafe"
)

const (
	wmSettingChange  = 0x001a
	wmSysColorChange = 0x0015
	wmThemeChanged   = 0x031a
	wmDpiChanged     = 0x02e0
)

var (
	regGetValue          = systemDLL("advapi32.dll").NewProc("RegGetValueW")
	systemParametersInfo = user32.NewProc("SystemParametersInfoW")
	getSysColor          = user32.NewProc("GetSysColor")
	getDpiForWindow      = user32.NewProc("GetDpiForWindow")
	getMetricsForDpi     = user32.NewProc("GetSystemMetricsForDpi")
	destroyIcon          = user32.NewProc("DestroyIcon")
)

func readTrayTheme() trayTheme {
	const getHighContrast = 0x42
	var contrast struct {
		size, flags uint32
		scheme      uintptr
	}
	contrast.size = uint32(unsafe.Sizeof(contrast))
	ok, _, _ := systemParametersInfo.Call(getHighContrast, uintptr(contrast.size), uintptr(unsafe.Pointer(&contrast)), 0)
	if ok != 0 && contrast.flags&1 != 0 {
		const colorWindow = 5
		background, _, _ := getSysColor.Call(colorWindow)
		return contrastTheme(uint32(background))
	}
	// This optional preference describes Windows surfaces, not individual apps.
	const dwordOnly = 0x10
	key, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	name, _ := syscall.UTF16PtrFromString("SystemUsesLightTheme")
	var light uint32
	size := uint32(unsafe.Sizeof(light))
	result, _, _ := regGetValue.Call(syscall.HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), dwordOnly, 0,
		uintptr(unsafe.Pointer(&light)), uintptr(unsafe.Pointer(&size)))
	return systemTheme(light, result == 0 && size == 4)
}

func trayIconSize() uintptr {
	const smallIconWidth = 49
	class, _ := syscall.UTF16PtrFromString("Shell_TrayWnd")
	taskbar, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(class)), 0)
	if taskbar != 0 {
		dpi, _, _ := getDpiForWindow.Call(taskbar)
		if dpi != 0 {
			if size, _, _ := getMetricsForDpi.Call(smallIconWidth, dpi); size != 0 {
				return size
			}
		}
	}
	size, _, _ := procGetSystemMetrics.Call(smallIconWidth)
	return max(size, 16)
}

// Return an owned handle at the requested size. The caller releases it
// after Shell_NotifyIcon copies the icon.
func loadTrayIcon(instance uintptr, theme trayTheme, symbol int, size uintptr) uintptr {
	const imageIcon = 1
	id := uintptr(int(theme) + symbol)
	icon, _, _ := procLoadImageW.Call(instance, id, imageIcon, size, size, 0)
	return icon
}
