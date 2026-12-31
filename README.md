```text
 ____     _   _    ____      ___      ____    _          /\     _____
/ ___|   | | | |  |  _ \    / _ \    / ___|  | |        /  \   |  __ \
\___ \   | | | |  | | | |  | | | |  | |      | |       / /\ \  | |__) |
 ___) |  | |_| |  | |_| |  | |_| |  | |___   | |____  / ____ \  |  ___/
|____/    \___/   |____/    \____/    \____|  |______  /_/    \_\ |_|
```

# OLED

*Still working? Your OLED doesn't have to.*

A lightweight screensaver for multi-monitor setups. Keep working on your other displays while four dim comets drift across your OLED.

[Download for Windows 11 x64](https://github.com/sudoclap/oled/releases) · v0.1.7 · [MIT](LICENSE)

## Give your OLED a break

1. Extract the ZIP and run `OLED-m1-idler.exe`.
2. On the first run, click **Identify**, then **Use display**. OLED remembers your choice.
3. Close the welcome message. After **two minutes** without activity on that display, the comets appear.

Move the mouse onto the OLED to bring it back, or press **Esc** if the active window is there. **Space** leaves the comets alone.

## Where did it go?

Double-click the tray icon for status. To stop monitoring, right-click it and choose **Exit OLED**, or run the EXE again and select **Yes**. The confirmation closes after four seconds.

OLED pauses when you lock Windows or put the PC to sleep. It checks the display again when you return. Use **Win + L** to lock your PC. The comets are terrible security guards.

## Small print

- OLED covers one selected display at a time on an extended desktop. Mirrored screens are excluded.
- OLED handles mouse and keyboard events in memory. It blocks ordinary keys aimed at the covered window. No keystroke logs, telemetry, network calls or autostart.
- Your display choice lives in `%LOCALAPPDATA%\OLED\config.json`. To pick again, exit OLED and rename the file.
- Leave panel care enabled. For longer breaks, use standby.

## Build it yourself

Run `build-windows.cmd` with Go 1.27 or later on Windows x64. The app uses only Go’s standard library and Windows APIs.

The EXE is unsigned. SmartScreen may show a warning. See [verification and privacy](SECURITY.md) for details.

[Tests](TESTING.md) · [How it works](SPEC.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md)
