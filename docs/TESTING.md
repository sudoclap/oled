# Windows 11 Test Checklist

Run this checklist on a Windows 11 PC with at least two displays. Automated Go tests and Windows cross-compilation do not replace physical monitor and input testing.

## Startup and display selection

- [ ] Start `OLED-Comet.exe` with no saved configuration.
- [ ] Confirm that the display picker lists only independent displays.
- [ ] Use **Identify** and verify that the marker appears on the intended physical monitor.
- [ ] Select the OLED display and confirm that the startup message names the selected monitor.
- [ ] Confirm that the tray icon appears and its tooltip says `OLED Comet - Monitoring`.
- [ ] Close the startup message and verify that OLED Comet remains available in the tray.
- [ ] Exit and restart OLED Comet; confirm that the saved monitor is selected without showing the picker.

## Idle timer and screensaver

- [ ] Work on a different display for two minutes. Check that a short reading pause of 15 seconds still allows activation.
- [ ] Leave all displays idle. If Windows keeps them on, check for activation after five minutes. Do not change the power plan.
- [ ] Return to a different display after three quiet minutes. Expect activation within one timer tick. Input on the selected display should restart the delay.
- [ ] Play fullscreen video or use F11 on the selected screen. Work elsewhere for two minutes. Check Fullscreen detected in the tray. Manual start must still work. Dismiss, wait for detection again, then exit fullscreen. Expect a fresh delay after detection clears.
- [ ] Repeat with a borderless game, an ordinary maximized window, auto-hidden taskbar, mixed DPI and a display left of the primary. Fullscreen on another monitor should never block activation.
- [ ] Try volume, mute, play/pause and track controls while covered and during the countdown. Include a Bluetooth device if available.
- [ ] Check each edge during panel pixel shift. Report exposed desktop strips or spill onto another monitor. Do not expand the overlay.
- [ ] Compare the EXE icon in Explorer and Task Manager on light and dark backgrounds. Check the small ring for white outlines.
- [ ] Confirm that the overlay covers only the selected display.
- [ ] Confirm that the background is pure black and four comets follow gentle arcs. Check the open ring, detached dot and three segmented trails. Watch for flicker or leftover marks at edges and corners.
- [ ] Confirm that the tray tooltip changes to `OLED Comet - Screensaver active`.
- [ ] Confirm that the animation stays within the selected display at its native resolution and aspect ratio.

## Multi-monitor input behavior

- [ ] On a three- or four-display desktop, select a non-primary OLED. Work on each remaining display during the idle period and after activation. Confirm only the selected display is covered.

- [ ] Move the mouse and type on each other display in turn. Confirm that the OLED overlay remains visible.
- [ ] Type ordinary letters while a window on the selected display has focus; confirm that the hidden application receives no letters.
- [ ] Press Space while a window on the selected display has focus; confirm that the overlay remains visible and Space is not sent to the obscured application.
- [ ] Press Escape while a window on the selected display has focus; confirm that the overlay closes and Escape is not sent to the application.
- [ ] Move or click the mouse on the selected display; confirm that the overlay closes.
- [ ] Test Alt+Tab, Alt+Esc, Ctrl+Esc, and Windows-key shortcuts while the overlay is visible.
- [ ] Test a foreground window that spans the selected display and a neighboring display, with the pointer on each side of the monitor boundary.

## Tray and lifecycle

- [ ] Right-click the tray icon. Check the selected display, status, About and Exit. Check Settings → Idle timeout → Automatic (2–5 min).
- [ ] Run the EXE again while monitoring, paused and active. Expect one four-second status banner on the selected display. The original controller PID and mode must stay unchanged. Repeat rapidly and check for one tray icon.
- [ ] Launch again with the display or shortcut picker open. The existing picker should come forward.
- [ ] Choose Exit while monitoring, paused and active. Repeat with the shortcut dialog open. Expect immediate shutdown without a confirmation, second process or success notice.
- [ ] In PowerShell run `Get-Process -Name OLED-Comet -ErrorAction SilentlyContinue` after Exit. Expect no output. Restart and verify that the saved shortcut is available.
- [ ] Restart Windows Explorer from Task Manager and confirm that the OLED Comet tray icon returns.
- [ ] Disconnect and reconnect the selected monitor; confirm that OLED Comet re-identifies the monitor or asks for a new selection rather than silently choosing another display.

## Local data and failure handling

- [ ] Inspect `%LOCALAPPDATA%\OLED Comet\config.json`; verify that it contains the version, display identity, timeout, animation, fullscreen setting and optional shortcut.
- [ ] Confirm that no log, cache, service, scheduled task, registry setting, or autostart entry is created.
- [ ] Test a malformed config file; confirm that OLED Comet reports an error and does not overwrite it automatically.
- [ ] Verify the release checksum before running the downloaded executable.

Record Windows build, monitor models, display topology, and any failures with the test results.

## Display and input regressions

- [ ] Maximize a window on each monitor in turn. With the pointer on a different monitor, verify that keyboard routing follows the window. Repeat with mixed DPI and negative display coordinates.
- [ ] Split a window evenly across the boundary and check pointer-based attribution. Repeat with 60% on one screen.
- [ ] Duplicate two displays. Confirm that neither can be selected. Any independent extended displays should remain eligible.
- [ ] Switch from Extend to Duplicate during monitoring and while covered. Verify that no mirrored overlay remains.
- [ ] Disconnect the target. Check Waiting for display while the picker is open. Reconnect and verify status.
- [ ] Simulate a hook installation failure. Expect Monitoring paused and no repeating errors.
- [ ] In Git Bash, run `sha256sum -c SHA256SUMS-v1.0.0.txt` from the unpacked release directory.

## Session and build checks

- [ ] Run the tests on Windows x64. Verify system procedures resolve and that the lock test clears transient input state.
- [ ] Lock Windows while monitoring, then while the comets are visible. Unlock and verify a fresh automatic delay both times.
- [ ] Lock, sleep, wake and unlock in that order. The session must remain paused until unlocked. Repeat after switching users and with an external display unplugged during sleep.
- [ ] Confirm Escape and Space work normally on each other display before and after resume. Check that holding Space during a transition leaves no stuck keys.
- [ ] Run repeated start, sleep, resume and exit cycles. Check CPU, private memory and GDI handles in Task Manager. Check for leftover processes after tray exit and restart.
- [ ] In a test profile, confirm a unique v0.1.11 display path and settings are reused. Oversized and malformed files should be rejected without rewriting them.
- [ ] Observe the running application with a process network monitor, separately from the build tools. Expect no app network traffic.

## Tray controls

- [ ] Launch with a saved display while typing elsewhere. The notice must take no focus and disappear after four seconds.
- [ ] Start now with the tray on the OLED. The menu release must leave the comets visible. Move deliberately to dismiss. Repeat with the tray on a different monitor.
- [ ] Use Dismiss from another screen. Confirm a fresh automatic delay.
- [ ] Select Pause → Until resumed while active. Wait more than two minutes, lock and unlock. Confirm Paused until Resume. Verify a fresh automatic delay after Resume.
- [ ] Open Change display, Identify a different screen, then Cancel. Check that config.json and target are unchanged. Repeat with Use display and verify the new selection after restart. Restore your usual target.
- [ ] Check pause across a display change. Test Cancel on initial setup and while waiting for a missing display.
- [ ] Check the four tray icons on light and dark desktops at 100% and 150%. Test repeated transitions for leaked GDI or USER objects.

## Display picker and resources

- [ ] Check About for v1.0.0 (rev. 2) and file properties for 1.0.0.2.
- [ ] Move the picker between 100%, 150% and 200% displays. Check scrolling, arrow keys, Tab, Identify, Enter and Escape. Cancel must leave the saved choice intact.
- [ ] Try foreground windows split 60/40, 50/50 and 40/60. Move the pointer before starting the overlay. Verify typing in an empty text editor on the other display.
- [ ] Compare a minute each of monitoring, active animation and pause. Run `.\tools\Measure-OLED-Comet.ps1 -Seconds 60` from PowerShell on the other display. Repeat after 100 start and dismiss cycles in each mode. Compare private memory and handles after warm-up. Inspect GDI and USER objects separately in Task Manager.

The optional Windows checks workflow runs only when started manually. It tests a hidden picker with 12 simulated entries, builds and verifies metadata. It does not publish artifacts or exercise real monitors.

## Theme-aware tray icons

- [ ] With OLED Comet running, switch Windows from Light to Dark and back. Check the ring on the taskbar and in the overflow panel. Switch only the app theme and verify the ring still follows Windows.
- [ ] Try a light and a dark contrast theme. Check the four symbols at 100%, 125%, 150% and 200% scaling. The Explorer file icon should stay the same.
- [ ] Choose Pause, restart Windows Explorer, then check that one icon returns with the correct symbol and tooltip. Resume and repeat while monitoring.
- [ ] Compare About, the menu and the tooltip after changing displays or disconnecting the target. Check that the automatic timing description agrees with activation.
- [ ] Repeat 20 theme and status changes. In Task Manager check USER and GDI counts after warm-up. Verify tray exit and restart.

## Display power

- [ ] Run `powercfg /requests` before launch and during animation. Check that OLED Comet adds no power request.
- [ ] Leave the PC untouched. Verify normal display timeout and sleep under your existing plan. Wake the PC and check for a fresh countdown.
- [ ] Repeat while manually paused. Confirm the tray still shows Paused.

## Orbit Comets

- [ ] Compare with v0.1.11 at normal viewing distance. Check 3440 × 1440, then a 16:9 screen if available. Use the same panel settings for each comparison.
- [ ] Let several comets fade and respawn. Check for flicker, rectangular edges, color changes at crossings and trails left behind after motion.
- [ ] Start, dismiss, pause and resume repeatedly. Check typing on the other display, lock and unlock, then verify tray exit and restart.
- [ ] Compare the PowerShell samples above against the previous build on the same PC.

For an optional one-hour simulation and benchmarks run these commands in Git Bash with Go installed.

```bash
# Set OLED_LONG_TEST=8 for the extended run.
OLED_LONG_TEST=1 go test -run TestHour -v -count=1 ./cmd/oled-comet
go test -run '^$' -bench 'Motion|Raster' -benchmem ./cmd/oled-comet
```

The simulation tracks pixels in test memory. It does not capture the desktop. Benchmarks exclude Windows presentation. On Windows, the normal test suite also copies a tile into an offscreen GDI bitmap and checks a pixel.

## Build checks

Use a supported Go 1.27+ patch release. Run `build-windows.cmd` for a local build. For a release, install the separate development tool and run

```bat
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
build-windows.cmd release
```

Put the Go bin directory on PATH. The release checks query the Go vulnerability database at build time. The scanner is never bundled. Run the checklist before publishing. Include the generated SHA-256 file and publish the EXE digest separately.

## Cleanup regressions

- [ ] Run TestOverlayWindowLifecycle on Windows. Verify WM_CLOSE dismisses the hidden window and WM_DESTROY clears active state. Confirm the next activation works.
- [ ] Hold a key as the overlay closes. Release it and check for stuck keys. Repeat with lock and resume.
- [ ] Disable a shortcut, then bind it again. On a disposable test profile simulate a failed settings save. Verify the previous binding still works or a clear warning appears.
- [ ] In a test build inject failures when removing a hook, Raw Input and a global shortcut. Expect one shutdown request and a short notice. Verify the process exits after the notice.

## v1.0.0 release gate

- [ ] Exit the previous build. Check that a clean profile asks for a display, v0.1.11 settings persist, and the legacy OLED directory stays untouched. Verify file properties, taskbar, desktop and Explorer icons.
- [ ] Where available, test one through six outputs, mixed portrait and ultrawide displays, negative origins and scaling from 100% to 200%. Check the startup and Identify banners.
- [ ] Switch between Automatic (2–5 min), one minute and Manual only. Verify Blackout stays completely black. Check ordinary typing, Space, Esc, pointer wake and fullscreen on each display.
- [ ] Assign Ctrl+Shift+O, hold it down and verify one toggle. Release and toggle again from each display. Try an occupied combination, cancel the dialog and confirm the previous shortcut still works. Restart with a conflict and check unrelated settings can still be saved.
- [ ] Start manually during a 15-minute pause. Dismiss, lock and unlock. Check the deadline and fresh countdown. Repeat through sleep and with Until resumed.
- [ ] Change display and restart to verify preference persistence. Restore defaults and verify the display stays selected and the shortcut is released.
- [ ] Repeat the exit and resource checks in both animation modes. Run the Windows Go tests and record results before public distribution.
