//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	qdcOnlyActivePaths         = 0x00000002
	errorInsufficientBuffer    = 122
	displayConfigGetSourceName = 1
	displayConfigGetTargetName = 2
	monitorInfoFlagPrimary     = 1
)

var (
	procGetDisplayConfigBufferSizes = user32.NewProc("GetDisplayConfigBufferSizes")
	procQueryDisplayConfig          = user32.NewProc("QueryDisplayConfig")
	procDisplayConfigGetDeviceInfo  = user32.NewProc("DisplayConfigGetDeviceInfo")
	monitorGeometryByName           map[string]monitorGeometry
	monitorGeometryCallback         = syscall.NewCallback(collectMonitorGeometryProc)
)

func enumerateActiveDisplays() ([]monitorCandidate, error) {
	geometries, err := enumerateMonitorGeometry()
	if err != nil {
		return nil, err
	}

	var pathCount, modeCount uint32
	result, _, _ := procGetDisplayConfigBufferSizes.Call(
		qdcOnlyActivePaths,
		uintptr(unsafe.Pointer(&pathCount)),
		uintptr(unsafe.Pointer(&modeCount)),
	)
	if result != 0 {
		return nil, fmt.Errorf("GetDisplayConfigBufferSizes failed with code %d", result)
	}

	var paths []displayConfigPathInfo
	for attempt := 0; attempt < 3; attempt++ {
		paths = make([]displayConfigPathInfo, pathCount)
		modes := make([]displayConfigModeInfo, modeCount)
		pathCapacity, modeCapacity := pathCount, modeCount

		var pathPointer, modePointer uintptr
		if len(paths) > 0 {
			pathPointer = uintptr(unsafe.Pointer(&paths[0]))
		}
		if len(modes) > 0 {
			modePointer = uintptr(unsafe.Pointer(&modes[0]))
		}

		result, _, _ = procQueryDisplayConfig.Call(
			qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&pathCapacity)),
			pathPointer,
			uintptr(unsafe.Pointer(&modeCapacity)),
			modePointer,
			0,
		)
		runtime.KeepAlive(paths)
		runtime.KeepAlive(modes)
		if result == 0 {
			paths = paths[:pathCapacity]
			break
		}
		if result != errorInsufficientBuffer {
			return nil, fmt.Errorf("QueryDisplayConfig failed with code %d", result)
		}
		result, _, _ = procGetDisplayConfigBufferSizes.Call(
			qdcOnlyActivePaths,
			uintptr(unsafe.Pointer(&pathCount)),
			uintptr(unsafe.Pointer(&modeCount)),
		)
		if result != 0 {
			return nil, fmt.Errorf("display topology changed while enumerating (code %d)", result)
		}
		if attempt == 2 {
			return nil, fmt.Errorf("display topology kept changing; retry after Windows finishes updating displays")
		}
	}

	candidates := make([]monitorCandidate, 0, len(paths))
	seen := make(map[string]bool)
	mirrored := false
	for _, path := range paths {
		if sharedSource(paths, path.SourceInfo) {
			mirrored = true
			continue
		}
		source, ok := getSourceDeviceName(path.SourceInfo)
		if !ok {
			continue
		}
		target, ok := getTargetDeviceName(path.TargetInfo)
		if !ok {
			continue
		}
		deviceName := syscall.UTF16ToString(source.ViewGDIName[:])
		geometry, exists := geometries[strings.ToLower(deviceName)]
		if !exists {
			continue
		}

		devicePath := syscall.UTF16ToString(target.MonitorDevicePath[:])
		friendly := syscall.UTF16ToString(target.MonitorFriendlyName[:])
		if friendly == "" {
			friendly = "Unknown monitor"
		}
		identity := monitorIdentityKey(devicePath, deviceName, target.EDIDManufacturerID, target.EDIDProductCodeID)
		if seen[identity] {
			continue
		}
		seen[identity] = true

		width := geometry.Rect.Right - geometry.Rect.Left
		height := geometry.Rect.Bottom - geometry.Rect.Top
		candidates = append(candidates, monitorCandidate{
			DeviceName:   deviceName,
			FriendlyName: friendly,
			DevicePath:   devicePath,
			IdentityKey:  identity,
			Rect:         geometry.Rect,
			Monitor:      geometry.Monitor,
			Primary:      geometry.Primary,
			Width:        width,
			Height:       height,
			EDIDVendor:   target.EDIDManufacturerID,
			EDIDProduct:  target.EDIDProductCodeID,
		})
	}

	if len(candidates) == 0 && mirrored {
		return nil, fmt.Errorf("OLED cannot cover mirrored displays independently. Select Extend in Windows Display settings and restart OLED")
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("Windows did not return any usable active display paths")
	}
	return candidates, nil
}

func getSourceDeviceName(source displayConfigPathSourceInfo) (displayConfigSourceDeviceName, bool) {
	var info displayConfigSourceDeviceName
	info.Header = displayConfigDeviceInfoHeader{
		Type:      displayConfigGetSourceName,
		Size:      uint32(unsafe.Sizeof(info)),
		AdapterID: source.AdapterID,
		ID:        source.ID,
	}
	result, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&info.Header)))
	return info, result == 0
}

func getTargetDeviceName(target displayConfigPathTargetInfo) (displayConfigTargetDeviceName, bool) {
	var info displayConfigTargetDeviceName
	info.Header = displayConfigDeviceInfoHeader{
		Type:      displayConfigGetTargetName,
		Size:      uint32(unsafe.Sizeof(info)),
		AdapterID: target.AdapterID,
		ID:        target.ID,
	}
	result, _, _ := procDisplayConfigGetDeviceInfo.Call(uintptr(unsafe.Pointer(&info.Header)))
	return info, result == 0
}

func enumerateMonitorGeometry() (map[string]monitorGeometry, error) {
	monitorGeometryByName = make(map[string]monitorGeometry)
	ok, _, _ := procEnumDisplayMonitors.Call(0, 0, monitorGeometryCallback, 0)
	if ok == 0 {
		return nil, fmt.Errorf("EnumDisplayMonitors failed")
	}
	return monitorGeometryByName, nil
}

func collectMonitorGeometryProc(hMonitor, _ uintptr, _ uintptr, _ uintptr) uintptr {
	var info monitorInfoEx
	info.CbSize = uint32(unsafe.Sizeof(info))
	ok, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 1
	}
	name := strings.ToLower(syscall.UTF16ToString(info.Device[:]))
	monitorGeometryByName[name] = monitorGeometry{
		Monitor: hMonitor,
		Rect:    info.Monitor,
		Primary: info.Flags&monitorInfoFlagPrimary != 0,
	}
	return 1
}
