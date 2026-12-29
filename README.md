```text
 ____     _   _    ____      ___      ____    _          /\     _____
/ ___|   | | | |  |  _ \    / _ \    / ___|  | |        /  \   |  __ \
\___ \   | | | |  | | | |  | | | |  | |      | |       / /\ \  | |__) |
 ___) |  | |_| |  | |_| |  | |_| |  | |___   | |____  / ____ \  |  ___/
|____/    \___/   |____/    \___/    \____|  |______  /_/    \_\  |_| 
```

# OLED

A small, offline OLED screensaver for Windows 11.

Current release: **v0.1.2**.

OLED covers one selected monitor with a black background and three dim, slowly moving particles after two minutes of monitor-specific inactivity.

## Features

- Select a display on first run. OLED briefly marks a monitor when **Identify** is pressed.
- Remembers the selected physical monitor using its Windows monitor device path when available.
- Black background with three small, randomly placed ambient particles in muted colors.
- Particles drift, fade in and out, and respawn at new positions. The animation scales to the selected display's resolution and aspect ratio.
- Only the small areas around moving particles are redrawn between frames.
- Mouse activity on the selected display dismisses the screensaver. **Space** or **Esc** dismisses it when the foreground window belongs to that display.
- Activity on other displays does not reset the selected display's idle timer or dismiss the overlay.
- The background process remains active after the overlay is dismissed. Run the EXE again to quit.
- No installer, autostart entry, network access, telemetry, services, registry writes, or third-party Go modules.

## Usage

1. Download `OLED-m1-idler.exe` from [Releases](https://github.com/sudoclap/oled/releases).
2. Run the EXE.
3. On first run, use **Identify** to mark the intended OLED monitor, then select **Use display**.
4. OLED remembers the selection for future launches.

The monitor selection is stored in `%LOCALAPPDATA%\OLED\config.json`. If the selected monitor is disconnected or its device path changes, OLED asks you to select a display again. To choose a different monitor manually, close OLED and delete that `config.json` file before restarting. In mirrored/clone mode, Windows exposes one logical display surface, so the overlay cannot blank only one of the mirrored panels.

The first-run selector does not assume that `DISPLAY1`, the primary display, or Windows Settings numbering identifies the OLED. It lists the active display paths returned by Windows and lets you verify the physical screen with the temporary identification marker.

## Build

Requires Go 1.22+ on Windows x64. The project uses the Go standard library only.

```bat
build-windows.cmd
```

Run tests with `go test ./...`. The build script creates `OLED-m1-idler.exe` in the repository root.

## OLED notes

Most of the panel remains digital black. The few illuminated particles use low-intensity colors and move continuously; they are a visual activity indicator, not a guarantee against burn-in. Keep the monitor's built-in OLED care features enabled. For longer breaks, use the monitor's standby or Windows display power settings.

## Privacy

OLED uses Windows Raw Input to detect activity and a temporary low-level keyboard hook to consume the wake keys while the overlay is visible. It does not log, store, or transmit keystrokes. No network calls are made.

## SmartScreen

Release binaries are currently unsigned. Windows may show a SmartScreen reputation warning for a new or unsigned executable. Verify the release SHA-256 checksum before running it.

## License

[MIT](LICENSE)
