# Roadmap

OLED protects one selected screen in an extended desktop. Simultaneous overlays, automatic OLED detection and a system-wide screensaver are outside the current scope.

## v0.1.10 — Adaptive idle and fullscreen awareness

- Evaluate two minutes while working elsewhere and five minutes when the whole desktop is idle.
- Investigate fullscreen behavior on the selected display, including paused video. Keep manual activation available.

## v0.1.11 — Optional settings

- Keep setup limited to display selection. Offer a tray submenu for an idle timeout, fullscreen behavior and an optional shortcut.
- Preserve current wake controls by default. Test conflicts before introducing global shortcuts.

## v0.2.0 — First public release candidate

- Capture a real Windows demo and review the shorter OLED.exe name before distribution.
- Freeze features and review Win32 boundaries, resource cleanup, documentation and reproducibility.
- Test extended desktops with mixed DPI, display changes, input routing and power transitions. Measure CPU, private memory and handle counts on Windows.

## Later ideas

- Consider optional animation intensity or styles within the same brightness and coverage limits.
- Expand Windows tests for mixed DPI, reconnects, clone mode, Explorer restart and windows spanning displays.
- Revisit release automation and Authenticode signing if distribution expands.
