```text
 ████  █   █  ████    ███    ████  █       ███   ████
█      █   █  █   █  █   █  █      █      █   █  █   █
 ███   █   █  █   █  █   █  █      █      █████  ████
    █  █   █  █   █  █   █  █      █      █   █  █
████    ███   ████    ███    ████  █████  █   █  █
```

# OLED Comet

*One screen takes a break. You keep working.*

Give one display a black background and a few dim, drifting comets. Keep typing, playing or watching on the others.

Windows 11 x64 · Portable · Offline · [MIT](LICENSE)

![Comets drift across the left display while the editor stays active on the right](docs/demo.gif)

*Illustration with a shorter wait and larger, brighter comets.*

## First orbit

1. Extract `OLED-Comet-v0.1.11.zip` and run `OLED-Comet.exe`.
2. Select a display, click **Identify** and check where the marker appears. Click **Use display**.
3. Close the welcome message. Right-click the tray icon and choose **Start screensaver now** to try it.

Move the mouse on the covered display to bring it back. **Esc** also works when the active window is there. **Space** leaves the saver alone.

Comet remembers your choice when Windows supplies a unique device path. Look for a four-second notice on your next launch. Use **Change display...** to pick again. The list numbers can differ from Windows Settings. Mirrored outputs are excluded.

## When does it start?

The default is **2 minutes** away from the selected display if you've worked elsewhere in the last 30 seconds. When the whole desktop is quiet, it's **5 minutes** from your last activity on that display.

Fullscreen on the selected display delays automatic starts, even with paused video. The countdown resets when Comet detects that fullscreen ended. Detection uses window size and position, so some games and borderless windows can fool it.

## Your call

Right-click the tray icon for **Settings**.

- **Idle timeout** offers Adaptive, 1, 2, 5, 10 or 15 minutes, or Manual only.
- **Animation** switches between Orbit Comets and a completely black screen.
- **Respect fullscreen apps** is on by default.
- **Keyboard shortcut** is optional. Try **Ctrl+Shift+O** to start or dismiss the saver from any display. Pick a combination you don't use elsewhere.
- **Restore defaults** keeps your display and any current pause.

Reading? Choose **Pause monitoring** for 15, 30 or 60 minutes, or until you resume. You can still start the saver manually during a pause or fullscreen. Dismissing it leaves an unexpired pause in place.

Choose **Exit OLED Comet** or run the EXE again and confirm. A temporary copy verifies shutdown and closes its confirmation after four seconds. Pauses end on exit.

## Small print

Comet processes input in memory and tries to block typing aimed at a covered window. Focus can be ambiguous across displays. Click the window you want before typing. To lock Windows, use **Win + L**. The comets are terrible security guards.

No network calls, telemetry, keystroke logs or autostart. Settings live in `%LOCALAPPDATA%\OLED Comet\config.json`. Comet leaves Windows sleep settings alone. Keep panel care enabled and use standby for longer breaks.

Coming from v0.1.10? Exit the old app first. Comet asks you to pick a display again and leaves the old settings untouched.

## Build

Run `build-windows.cmd` with Go 1.27 or later on Windows x64. Only the standard library and Windows APIs are needed. [Icon resources](assets/README.md) are included.

The EXE is unsigned. SmartScreen may warn you. See [verification and privacy](SECURITY.md).

[Tests](TESTING.md) · [How it works](SPEC.md) · [Changelog](CHANGELOG.md) · [Roadmap](ROADMAP.md)
