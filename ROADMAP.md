# Roadmap

## v2.0.0 — Configurable wake key

- Offer a startup choice between the default **Space / Escape** keys and a custom wake key.
- Let the user press one non-modifier key (for example, Page Up) to select it.
- Save the selection in a small per-user settings file; do not write to the registry.
- Consume the selected key only while the overlay is visible and the foreground window belongs to the selected display.
- Reuse the existing temporary low-level keyboard hook. No extra polling should be required.

## Possible later improvements

- Configurable idle timeout.
- Optional brightness/intensity setting for the ambient particles.
- Optional tray controls for pause and quit.
- Windows 11 integration tests covering mixed-DPI layouts, monitor reconnection, clone mode, and windows spanning displays.
- Automated release builds and SHA-256 checksums; consider Authenticode signing if distribution expands.

Keep the core application small and avoid unnecessary UI or animation features.
