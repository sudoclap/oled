```text
 ████  █   █  ████    ███    ████  █       ███   ████
█      █   █  █   █  █   █  █      █      █   █  █   █
 ███   █   █  █   █  █   █  █      █      █████  ████
    █  █   █  █   █  █   █  █      █      █   █  █
████    ███   ████    ███    ████  █████  █   █  █
```

# OLED Comet

*One screen takes a break. You keep working.*

Give one display a black background and a few drifting comets while you use the others. Prefer total darkness? Choose **Blackout**.

Windows 11 x64 · Portable · Offline · [MIT](LICENSE)

![The left display fades to black with moving comets while typing continues on the right](docs/demo.gif)

*Illustration with a shorter wait and larger, brighter comets.*

## First orbit

1. Open **Releases**, download `OLED-Comet-v1.0.0-windows-x64.zip` and extract it.
2. Run `OLED-Comet.exe`. Pick a display and click **Identify** to check where the marker appears. Click **Use display**.
3. Close the welcome message. Right-click the tray icon and choose **Start now** for a preview.

Move the mouse on the covered screen to return. **Esc** works when the active window is there. **Space** leaves the saver alone.

Comet remembers your display when Windows supplies a unique device path. A four-second notice confirms startup next time. Use **Change display...** to pick again. List numbers can differ from Windows Settings. Mirrored outputs are excluded.

## When does it start?

**Automatic (2–5 min)** starts Comet after 2 minutes away from the selected display when you're working elsewhere, or 5 minutes when the desktop is quiet. Activity in the last 30 seconds counts as working.

Fullscreen on that display delays automatic starts. A new countdown begins when Comet detects that fullscreen has ended. Detection uses window geometry, so some games and borderless windows can fool it.

## Your call

Right-click the tray icon and open **Settings**.

| Setting | Options |
| --- | --- |
| Idle timeout | Automatic (2–5 min), 1, 2, 5, 10 or 15 minutes, or Manual only |
| Animation | Orbit Comets or Blackout |
| Respect fullscreen apps | On by default |
| Keyboard shortcut | Off by default. Try Ctrl+Shift+O to start or dismiss from any screen. |

**Restore defaults** keeps your display and any current pause.

Reading? Choose **Pause** for 15, 30 or 60 minutes, or until you resume. You can still start the saver manually during a pause or fullscreen. Dismissing it keeps any remaining pause.

Choose **Dismiss** to uncover the display or **Exit** to quit immediately. Running the EXE again shows the current status.

## Small print

Comet processes input in memory and tries to block typing aimed at a covered window. Focus can be ambiguous across displays. Click the window you want before typing. To lock Windows, use **Win + L**. The comets are terrible security guards.

No network calls, telemetry, keystroke logs or autostart. Preferences live in `%LOCALAPPDATA%\OLED Comet\config.json`. Windows controls sleep. Keep panel care enabled and use standby for longer breaks.

The EXE is unsigned. SmartScreen may warn you. See [verification and privacy](SECURITY.md).

## Build

Run `build-windows.cmd` from the source folder with Go 1.27 or later on Windows x64. The app uses the Go standard library and Windows APIs. [Icon resources](assets/README.md) are included.

[Source](cmd/oled-comet) · [Tests](docs/TESTING.md) · [How it works](docs/SPEC.md) · [Changelog](CHANGELOG.md) · [Roadmap](docs/ROADMAP.md)
