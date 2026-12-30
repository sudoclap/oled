# Roadmap

## v2.0.0 — Configurable behavior

- Offer a startup choice between the default **Space / Escape** wake keys and one custom wake key.
- Let the user press one non-modifier key (for example, Page Up) to select it.
- Save the selection in the versioned per-user configuration file; do not write to the registry.
- Consume the selected key only while the overlay is visible and the foreground window is attributed to the selected display.
- Add a configurable idle timeout while retaining 120 seconds as the default.
- Offer a small set of optional minimalist animation styles, all subject to the same brightness and illuminated-area limits.
- Reuse the current input hook, configuration layer, and animation renderer. Avoid extra polling or external graphics dependencies.

## Later improvements

- Optional animation intensity setting with a conservative default.
- Manual monitor re-selection from the tray menu.
- Automated Windows 11 integration tests for mixed-DPI layouts, monitor reconnection, clone mode, Explorer restart, and windows spanning displays.
- Automated release builds and SHA-256 checksums; consider Authenticode signing if distribution expands.

Keep the core application small. New options must not weaken OLED protection or make normal use more complicated.
