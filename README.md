```text
 ____     _   _    ____      ___      ____    _          /\     _____
/ ___|   | | | |  |  _ \    / _ \    / ___|  | |        /  \   |  __ \
\___ \   | | | |  | | | |  | | | |  | |      | |       / /\ \  | |__) |
 ___) |  | |_| |  | |_| |  | |_| |  | |___   | |____  / ____ \  |  ___/
|____/    \___/   |____/    \____/    \____|  |______  /_/    \_\ |_|
```

# OLED

A small, offline OLED screensaver for Windows 11.

Current release: **v0.1.4** · Windows 11 x64 · Go standard library only.

OLED blanks one selected physical display after two minutes of display-specific inactivity. The screen stays predominantly black, with four dim moving comets to show that the screensaver is active.

## How it works

1. Run `OLED-m1-idler.exe`.
2. On first launch, use **Identify** to mark a physical display, then choose **Use display**. OLED remembers the display for later launches.
3. OLED shows a startup confirmation and adds an icon to the Windows system tray. Close the confirmation to leave OLED running in the tray.
4. After **two minutes without input attributed to the selected display**, the screensaver appears on that display only.
5. Mouse activity on the selected display, **Space**, or **Escape** dismisses the screensaver. Activity on other displays does not reset its idle timer or dismiss it.

The tray tooltip shows **Monitoring** or **Screensaver active**. Right-click the icon for status and exit options; double-click it to show the current status. If Windows Explorer restarts, OLED re-adds its tray icon.

## Keyboard behavior while the screensaver is visible

OLED uses a temporary keyboard hook only while the overlay is visible.

- **Space** and **Escape** dismiss the overlay when the foreground window belongs to the selected display. The wake key press is consumed.
- Ordinary key presses directed to an application on the selected display are blocked while the overlay is visible. They are not sent to the application behind the overlay.
- Common Windows navigation shortcuts such as **Alt+Tab**, **Alt+Esc**, **Ctrl+Esc**, and Windows-key shortcuts remain available.
- Keyboard input directed to a window on another display is passed through.

Windows does not assign a physical keyboard to an individual monitor. OLED attributes keyboard input using the foreground window. If a window spans displays, the pointer position is used as a best-effort tie-breaker.

## Screensaver

- Pure-black background (`RGB 0, 0, 0`).
- Four small, moving comets with short, fading one-pixel trails.
- Muted colors; palette channels are capped at 28/255 before fading.
- Randomized positions, directions, lifetimes, and colors. New positions avoid the comet's previous spawn point and nearby active comets where possible.
- Approximately 15 FPS while visible. Only the small regions around moving comets are invalidated.
- Coordinates are based on the selected display's actual pixel dimensions, so the animation adapts to 16:9, 21:9, 21:10, 32:9, and other formats.

The animation is deliberately restrained. Its estimated illuminated pixel footprint is below 0.05% of a 1280 × 720 canvas at peak; this is a geometric software estimate, not a measurement of emitted light or a guarantee against burn-in. Keep the monitor's built-in OLED care features enabled. For longer breaks, use the monitor's standby or Windows display power settings.

## Display selection and local data

OLED enumerates active Windows display paths and identifies monitors using their device path and available EDID information. It does not assume that `DISPLAY1`, the primary display, or the number shown in Windows Settings identifies the OLED.

The selected display identity is stored in:

```text
%LOCALAPPDATA%\OLED\config.json
```

This is the only persistent application file. It stores the configuration version and selected display identity; it does not contain input history. Configuration updates use a temporary file in the same directory and replace the previous file after a successful write. A forced termination during a write may leave a temporary `.config-*.tmp` file.

If the selected display is disconnected or its device path changes, OLED asks you to select a display again. To choose another display manually, exit OLED and remove `config.json` before restarting.

In mirrored/clone mode, Windows exposes one logical display surface. An application cannot blank only one physical panel in that clone group.

## Exit and process shutdown

There are two ways to exit OLED:

- Right-click the tray icon and choose **Exit OLED**, then confirm.
- Run `OLED-m1-idler.exe` again. OLED asks whether you want to exit the existing instance; choose **Yes** to close it or **No** to leave it running.

OLED removes its tray icon, stops its timers, unregisters Raw Input, removes the temporary keyboard hook, destroys its windows, releases its GDI resources, and exits. The process requesting shutdown waits for a Windows process handle to become signaled. For a tray-initiated exit, a short-lived helper is started before the controller receives the shutdown request; when the EXE is launched a second time, that second instance performs the wait. In both cases, success is shown only after Windows signals that the controller has terminated.

While the final success message is open, only the short-lived requester remains; it does not monitor input or control a display. Click **OK** to close it. After the message is closed, no OLED process remains. If Windows cannot verify shutdown within 20 seconds, OLED shows an error instead of claiming that it has exited.

No process runs after you close the final confirmation. OLED does not start automatically with Windows.

## Code map

- `main_windows.go` — application startup, message loop, and controller state.
- `display_windows.go` / `picker_windows.go` — Windows display enumeration and monitor selection.
- `input_windows.go` / `logic.go` — Raw Input, display attribution, and keyboard shielding policy.
- `overlay_windows.go` / `animation.go` — full-screen overlay and comet animation.
- `lifecycle_windows.go` — tray integration, single-instance control, and verified shutdown.
- `config.go` — versioned per-user configuration and atomic writes.

The project intentionally keeps these components small and uses the Go standard library only.

## Build and test

Requires Go 1.22 or later on Windows x64. No third-party Go modules are used.

```bat
build-windows.cmd
```

Run the logic and configuration tests with:

```bash
go test ./...
go test -race ./...
```

The build script runs tests and `go vet`, then creates `OLED-m1-idler.exe` in the repository root.

See [TESTING.md](TESTING.md) for the manual Windows test checklist.

## Privacy and system changes

OLED makes no network calls and includes no telemetry. It does not install a service, scheduled task, autostart entry, or registry setting. It does not log or store keystrokes. Input is processed in memory only to attribute activity to the selected display and to protect the application behind the overlay.

## SmartScreen

Release binaries are currently unsigned. Windows may show a SmartScreen reputation warning for a new or unsigned executable. Verify the SHA-256 checksum published with each release before running it.

## License

[MIT](LICENSE)
