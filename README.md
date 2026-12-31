```text
 ____     _   _    ____      ___      ____    _          /\     _____
/ ___|   | | | |  |  _ \    / _ \    / ___|  | |        /  \   |  __ \
\___ \   | | | |  | | | |  | | | |  | |      | |       / /\ \  | |__) |
 ___) |  | |_| |  | |_| |  | |_| |  | |___   | |____  / ____ \  |  ___/
|____/    \___/   |____/    \____/    \____|  |______  /_/    \_\ |_|
```

# OLED

Protect one OLED display while you work on another.

**v0.1.6** · Windows 11 x64 · Portable · MIT

## Quick start

1. Run `OLED-m1-idler.exe`. On first launch, click **Identify**, then **Use display** on the matching row.
2. Close the startup notice. The tray icon shows **Monitoring**.
3. After two minutes of inactivity on the selected display, four dim comets move across a black background. You can keep working on your other display.

Move the mouse onto the protected screen to uncover it. **Esc** also works when the foreground window belongs to that screen. **Space** never wakes the screen. Monitoring resumes after you dismiss the screensaver.

## Stop OLED

Right-click the tray icon and choose **Exit OLED**, or run the EXE again. Choose **Yes** to stop monitoring. **No** is the default.

A temporary process waits for Windows to confirm that the monitor process has exited. Its success notice closes after four seconds or when you click **OK**. If verification fails, OLED reports the problem. After a tray helper startup failure, dismiss the warning to finish exiting.

Double-click the tray icon to check the status. **Waiting for display** means you need to reconnect or select a display. For **Monitoring paused**, check the error and restart OLED.

## Display and keyboard behavior

Use an extended desktop. OLED covers one display at a time and skips mirrored outputs. If Windows cannot supply a stable device path, OLED asks you to confirm the display again on the next launch or layout change.

Keyboard activity follows the foreground window. For a near-even split between displays, the pointer breaks the tie. While the selected screen is covered, OLED blocks ordinary keys directed there, including Space. The temporary keyboard hook stays until blocked keys are released. Common Windows navigation shortcuts remain available. OLED is a screensaver, not a security lock.

Keep the monitor’s built-in panel care enabled. Use standby for longer breaks. A screensaver cannot guarantee protection against burn-in.

## Local data

OLED uses Windows input events in memory. It does not log keystrokes, contact a server, collect telemetry or enable autostart. It saves only the configuration version and display identity in `%LOCALAPPDATA%\OLED\config.json`, using a temporary file during updates. If LOCALAPPDATA is unavailable, it uses the user configuration directory.

To choose a different display, exit OLED and rename the configuration file before starting again.

## Build and verify

Run `build-windows.cmd` with Go 1.22 or later on Windows x64. The script runs tests and vet before building the EXE. Only the Go standard library and Windows system APIs are required.

The EXE is unsigned and may trigger SmartScreen. From the extracted release directory, run `sha256sum -c SHA256SUMS-v0.1.6.txt` in Git Bash. A matching checksum verifies file consistency, not publisher identity.

[Specification](SPEC.md) · [Windows tests](TESTING.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md) · [License](LICENSE)
