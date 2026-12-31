# Roadmap

OLED protects one selected screen in an extended desktop. Simultaneous overlays, automatic OLED detection and a system-wide screensaver are outside the current scope.

## v0.1.9 — Ambient Comets

- Feedback from a 34-inch ultrawide OLED running v0.1.6 was that the comets were barely visible. Prioritize larger heads, longer tapered tails and graceful motion before raising brightness.
- Test at normal viewing distance on 3440 × 1440 and 16:9. Keep unused pixels black. Compare illuminated area and CPU use with v0.1.8 revision 2.
- Fade comets before they leave the screen and distribute new paths across underused regions.
- Evaluate staggered lifetimes and short individual rests while keeping a visible activity cue.

## v0.2.0 — First public release candidate

- Capture a real Windows demo and review the shorter OLED.exe name before distribution.
- Freeze features and review Win32 boundaries, resource cleanup, documentation and reproducibility.
- Test extended desktops with mixed DPI, display changes, input routing and power transitions. Measure CPU, private memory and handle counts on Windows.

## Configurable behavior

- Offer a startup choice between the default **Escape** wake key and one custom wake key.
- Keep Space excluded from the default wake behavior; it remains suppressed while the overlay covers the selected display.
- Let the user press one non-modifier key (for example, Page Up) to select it.
- Save the selection in the versioned per-user configuration file; do not write to the registry.
- Consume the selected key only while the overlay is visible and the foreground window is attributed to the selected display.
- Add a configurable idle timeout while retaining 120 seconds as the default.
- Offer a small set of optional minimalist animation styles, all subject to the same brightness and illuminated-area limits.
- Reuse the current input hook, configuration layer, and animation renderer. Avoid extra polling or external graphics dependencies.

## Later improvements

- Optional animation intensity setting with a conservative default.
- Automated Windows 11 integration tests for mixed-DPI layouts, monitor reconnection, clone mode, Explorer restart, and windows spanning displays.
- Automated release builds and SHA-256 checksums; consider Authenticode signing if distribution expands.

Keep the core application small. New options must not weaken OLED protection or make normal use more complicated.
