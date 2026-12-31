# Windows 11 Test Checklist

Run this checklist on a Windows 11 PC with at least two displays. Automated Go tests and Windows cross-compilation do not replace physical monitor and input testing.

## Startup and display selection

- [ ] Start `OLED-m1-idler.exe` with no saved configuration.
- [ ] Confirm that the display picker lists only independent displays.
- [ ] Use **Identify** and verify that the marker appears on the intended physical monitor.
- [ ] Select the OLED display and confirm that the startup message names the selected monitor.
- [ ] Confirm that the tray icon appears and its tooltip says `OLED - Monitoring`.
- [ ] Close the startup message and verify that OLED remains available in the tray.
- [ ] Exit and restart OLED; confirm that the saved monitor is selected without showing the picker.

## Idle timer and screensaver

- [ ] Leave the selected OLED display unused for 120 seconds.
- [ ] Confirm that the overlay covers only the selected display.
- [ ] Confirm that the background is pure black and four dim comets move with short fading trails.
- [ ] Confirm that the tray tooltip changes to `OLED - Screensaver active`.
- [ ] Confirm that the animation stays within the selected display at its native resolution and aspect ratio.

## Multi-monitor input behavior

- [ ] Move the mouse and type on the other display; confirm that the OLED overlay remains visible.
- [ ] Type ordinary letters while a window on the selected display has focus; confirm that the hidden application receives no letters.
- [ ] Press Space while a window on the selected display has focus; confirm that the overlay remains visible and Space is not sent to the obscured application.
- [ ] Press Escape while a window on the selected display has focus; confirm that the overlay closes and Escape is not sent to the application.
- [ ] Move or click the mouse on the selected display; confirm that the overlay closes.
- [ ] Test Alt+Tab, Alt+Esc, Ctrl+Esc, and Windows-key shortcuts while the overlay is visible.
- [ ] Test a foreground window that spans both displays, with the pointer on each side of the monitor boundary.

## Tray and lifecycle

- [ ] Right-click the tray icon; verify status, selected display, **Show status**, and **Exit OLED**.
- [ ] Choose **Exit OLED**, select **No**, and confirm that monitoring continues.
- [ ] Choose **Exit OLED**, select **Yes**, and confirm that the success message appears only after the controller exits.
- [ ] Test both manual dismissal and automatic closure after four seconds with focus elsewhere. Then run `Get-Process -Name OLED-m1-idler -ErrorAction SilentlyContinue`; expect no output.
- [ ] Start OLED again, then launch the EXE a second time. Choose **No** and verify that the original instance remains active. Repeat and choose **Yes**; verify the confirmed shutdown.
- [ ] Restart Windows Explorer from Task Manager and confirm that the OLED tray icon returns.
- [ ] Disconnect and reconnect the selected monitor; confirm that OLED re-identifies the monitor or asks for a new selection rather than silently choosing another display.

## Local data and failure handling

- [ ] Inspect `%LOCALAPPDATA%\OLED\config.json`; verify that it contains only the version and selected monitor identity.
- [ ] Confirm that no log, cache, service, scheduled task, registry setting, or autostart entry is created.
- [ ] Test a malformed config file; confirm that OLED reports an error and does not overwrite it automatically.
- [ ] Verify the release checksum before running the downloaded executable.

Record Windows build, monitor models, display topology, and any failures with the test results.

## v0.1.6 regression checks

- [ ] Maximize a window on each monitor in turn. With the pointer on the other monitor, verify that keyboard routing follows the window. Repeat with mixed DPI and negative display coordinates.
- [ ] Split a window evenly across the boundary and check pointer-based attribution. Repeat with 60% on one screen.
- [ ] Duplicate two displays. Confirm that neither can be selected. If a third screen is extended, only that screen should remain eligible.
- [ ] Switch from Extend to Duplicate during monitoring and while covered. Verify that no mirrored overlay remains.
- [ ] Disconnect the target. Check Waiting for display while the picker is open. Reconnect and verify status.
- [ ] Simulate a hook installation failure. Expect Monitoring paused and no repeating errors.
- [ ] Check No is the default in both exit dialogs. Test a blocked helper launch and verify that closing the warning stops monitoring without a success message.
- [ ] In Git Bash, run `sha256sum -c SHA256SUMS-v0.1.6.txt` from the unpacked release directory.
