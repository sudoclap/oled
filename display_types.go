package main

import (
	"fmt"
	"strings"
)

type luid struct {
	LowPart  uint32
	HighPart int32
}

type displayConfigDeviceInfoHeader struct {
	Type      uint32
	Size      uint32
	AdapterID luid
	ID        uint32
}

type displayConfigPathSourceInfo struct {
	AdapterID   luid
	ID          uint32
	ModeInfoIdx uint32
	StatusFlags uint32
}

type displayConfigRational struct {
	Numerator   uint32
	Denominator uint32
}

type displayConfigPathTargetInfo struct {
	AdapterID        luid
	ID               uint32
	ModeInfoIdx      uint32
	OutputTechnology uint32
	Rotation         uint32
	Scaling          uint32
	RefreshRate      displayConfigRational
	ScanLineOrdering uint32
	TargetAvailable  int32
	StatusFlags      uint32
}

type displayConfigPathInfo struct {
	SourceInfo displayConfigPathSourceInfo
	TargetInfo displayConfigPathTargetInfo
	Flags      uint32
}

type displayConfigModeInfo struct {
	InfoType  uint32
	ID        uint32
	AdapterID luid
	Data      [48]byte
}

type displayConfigSourceDeviceName struct {
	Header      displayConfigDeviceInfoHeader
	ViewGDIName [32]uint16
}

type displayConfigTargetDeviceName struct {
	Header              displayConfigDeviceInfoHeader
	Flags               uint32
	OutputTechnology    uint32
	EDIDManufacturerID  uint16
	EDIDProductCodeID   uint16
	ConnectorInstance   uint32
	MonitorFriendlyName [64]uint16
	MonitorDevicePath   [128]uint16
}

type monitorCandidate struct {
	DeviceName   string
	FriendlyName string
	DevicePath   string
	IdentityKey  string
	Rect         rect
	Monitor      uintptr
	Primary      bool
	Width        int32
	Height       int32
	EDIDVendor   uint16
	EDIDProduct  uint16
}

type monitorGeometry struct {
	Monitor uintptr
	Rect    rect
	Primary bool
}

func monitorIdentityKey(devicePath, gdiName string, vendor, product uint16) string {
	if devicePath != "" {
		return "PATH:" + strings.ToLower(devicePath)
	}
	if vendor != 0 || product != 0 {
		return fmt.Sprintf("EDID:%04X:%04X:%s", vendor, product, strings.ToLower(gdiName))
	}
	return "GDI:" + strings.ToLower(gdiName)
}
