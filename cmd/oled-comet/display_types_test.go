package main

import (
	"testing"
	"unsafe"
)

func TestDisplayConfigStructureLayouts(t *testing.T) {
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"DISPLAYCONFIG_DEVICE_INFO_HEADER", unsafe.Sizeof(displayConfigDeviceInfoHeader{}), 20},
		{"DISPLAYCONFIG_PATH_SOURCE_INFO", unsafe.Sizeof(displayConfigPathSourceInfo{}), 20},
		{"DISPLAYCONFIG_PATH_TARGET_INFO", unsafe.Sizeof(displayConfigPathTargetInfo{}), 48},
		{"DISPLAYCONFIG_PATH_INFO", unsafe.Sizeof(displayConfigPathInfo{}), 72},
		{"DISPLAYCONFIG_MODE_INFO", unsafe.Sizeof(displayConfigModeInfo{}), 64},
		{"DISPLAYCONFIG_SOURCE_DEVICE_NAME", unsafe.Sizeof(displayConfigSourceDeviceName{}), 84},
		{"DISPLAYCONFIG_TARGET_DEVICE_NAME", unsafe.Sizeof(displayConfigTargetDeviceName{}), 420},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s size = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestMonitorIdentityPrefersDevicePath(t *testing.T) {
	got := monitorIdentityKey(`\\?\DISPLAY#LGD1234#abc`, `\\.\DISPLAY2`, 0x1E6D, 0x1234)
	want := `PATH:\\?\display#lgd1234#abc`
	if got != want {
		t.Fatalf("monitorIdentityKey() = %q, want %q", got, want)
	}
}

func TestMonitorIdentityFallsBackToEDID(t *testing.T) {
	got := monitorIdentityKey("", `\\.\DISPLAY2`, 0x1E6D, 0x1234)
	want := `EDID:1E6D:1234:\\.\display2`
	if got != want {
		t.Fatalf("monitorIdentityKey() = %q, want %q", got, want)
	}
}

func TestSharedSource(t *testing.T) {
	a := displayConfigPathSourceInfo{ID: 3, AdapterID: luid{LowPart: 1}}
	b := a
	b.AdapterID.LowPart++
	c := a
	c.ID++
	clone := a
	clone.StatusFlags = 1
	paths := []displayConfigPathInfo{{SourceInfo: a}, {SourceInfo: b}, {SourceInfo: c}, {SourceInfo: clone}}
	if !sharedSource(paths, a) || !sharedSource(paths, clone) || sharedSource(paths, b) || sharedSource(paths, c) {
		t.Fatal("only the two paths with matching adapter and source ID should be excluded")
	}
}

func TestAutomaticSelectionRequiresDevicePath(t *testing.T) {
	for _, id := range []string{"GDI:display1", "EDID:0001:1234:display1", ""} {
		if _, found := findCandidateByIdentity([]monitorCandidate{{IdentityKey: id}}, id); found {
			t.Errorf("automatically restored weak identity %q", id)
		}
	}
	if _, found := findCandidateByIdentity([]monitorCandidate{{IdentityKey: "PATH:abc"}}, "PATH:ABC"); !found {
		t.Fatal("device path did not match")
	}
}

func TestAmbiguousDisplayNeverRestores(t *testing.T) {
	for _, ids := range [][]monitorCandidate{{{IdentityKey: "PATH:"}}, {{IdentityKey: "PATH:one"}, {IdentityKey: "PATH:ONE"}}} {
		if _, ok := findCandidateByIdentity(ids, ids[0].IdentityKey); ok {
			t.Fatal("restored ambiguous identity")
		}
	}
}
