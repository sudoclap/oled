```text
 ████  █   █  ████    ███    ████  █       ███   ████
█      █   █  █   █  █   █  █      █      █   █  █   █
 ███   █   █  █   █  █   █  █      █      █████  ████
    █  █   █  █   █  █   █  █      █      █   █  █
████    ███   ████    ███    ████  █████  █   █  █
```

# OLED

*One screen takes a break. You keep working.*

A lightweight Windows screensaver for multi-monitor setups. Built for OLED, useful on any display.

[Download for Windows 11 x64](https://github.com/sudoclap/oled/releases) · v0.1.10 · Portable · Offline · [MIT](LICENSE)

![Orbit comets wrap around one display while you type on another](docs/demo.gif)

*Illustration with a shorter wait and larger, brighter comets.*

## Give your OLED a break

1. Extract the ZIP and run `OLED-m1-idler.exe`.
2. Select a row and click **Identify**. If the marker lands on your OLED, click **Use display**. OLED remembers the screen when Windows provides a stable device path.
3. Close the welcome message. Want a preview? Right-click the tray icon and choose **Start screensaver now**.

## When does it start?

Leave the selected screen alone for **2 minutes** while working elsewhere. If the whole desktop is quiet, OLED waits **5 minutes** from your last activity on the selected display. Return to another screen between those marks and the saver can start right away. Brief pauses of up to 30 seconds count as working.

Fullscreen on the selected display delays automatic starts, even with a paused video. Once OLED detects that fullscreen has ended, the timer starts over. **Start screensaver now** skips the wait and the fullscreen check.

Move the mouse on the covered display to return, or press **Esc** if the active window is there. **Space** leaves it alone. Standard media keys still work.

Already picked a screen? A four-second notice means OLED is running. Use **Change display...** in the tray to pick again. The numbers in the list belong to OLED and can differ from Windows Settings.

## Coffee break?

Right-click the Orbit Comet icon in the system tray. The ring follows your Windows theme. A solid teal ring is the fallback.

- **Dismiss screensaver** brings the desktop back.
- **Pause monitoring** is handy for reading or windowed video. **Resume monitoring** restarts the timer.
- **Change display...** lets you pick another screen. **Cancel** keeps the previous choice.
- **About OLED** shows the version, display and status. A double-click works too.

To quit, choose **Exit OLED** or run the EXE again and select **Yes**. A short-lived copy checks that the main process has stopped. The confirmation closes after four seconds.

OLED leaves Windows sleep settings alone. Manual pause survives sleep and locking until you resume or quit. Use **Win + L** to lock Windows. The comets are terrible security guards.

## Small print

- OLED covers one selected display at a time on an extended desktop. Mirrored screens are excluded.
- OLED handles mouse and keyboard events in memory. It tries to block typing aimed at the covered window. For windows split almost evenly across two screens, the pointer breaks the tie. Click the window you want to use before typing. No keystroke logs, telemetry, network calls or autostart.
- Fullscreen detection uses window geometry. A borderless window can look fullscreen, and some games or overlays can hide a match. OLED never checks what you are watching.
- Your display choice lives in `%LOCALAPPDATA%\OLED\config.json`.
- Leave panel care enabled. For longer breaks, use standby.

## Build it yourself

Run `build-windows.cmd` with Go 1.27 or later on Windows x64. The app uses only Go’s standard library and Windows APIs. The [icon resources](assets/README.md) are included.

The EXE is unsigned. SmartScreen may show a warning. See [verification and privacy](SECURITY.md) for details.

[Tests](TESTING.md) · [How it works](SPEC.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md)
