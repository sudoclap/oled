# OLED — Technical Specification

## Target

- Windows 11 x64.
- Go 1.22 or later; standard library only.
- Executable: `OLED-m1-idler.exe`.
- No installer, autostart configuration, network access, telemetry, services, registry writes, or third-party modules.

## Display selection

- Enumerate active display paths with `GetDisplayConfigBufferSizes` and `QueryDisplayConfig`.
- Retrieve the GDI source name and monitor friendly name/device path with `DisplayConfigGetDeviceInfo`.
- Correlate GDI source names with `HMONITOR` handles and physical-pixel rectangles from `EnumDisplayMonitors` and `GetMonitorInfoW`.
- On first run, let the user identify a candidate by briefly showing a small marker on that monitor, then explicitly select it.
- Persist the selected monitor identity in `%LOCALAPPDATA%\OLED\config.json`.
- Prefer the monitor device path as the identity key. If unavailable, fall back to EDID identifiers plus the GDI source name, then to the GDI name alone.
- If the saved identity is not present, ask the user to select again. Never silently fall back to the primary display or a different monitor.
- Windows does not expose a universally reliable public API that directly maps the display number shown by Settings to a physical monitor. OLED therefore uses an explicit visual identification step instead of assuming `DISPLAY1` means Settings' Display 1.
- In clone/mirror mode, Windows exposes a shared logical display surface; an application cannot blank only one physical panel in that clone group.

## Screensaver behavior

- Show a borderless, topmost, non-activating overlay over the selected monitor only.
- Use RGB(0, 0, 0) as the background.
- Render three small ambient particles in muted colors. Particle positions, directions, lifetimes, and palette choices vary.
- Particles move slowly, fade in/out, and respawn at new locations. They are not fixed UI elements or persistent trails.
- Run the animation at approximately 15 FPS only while the overlay is visible.
- Particle coordinates are relative to the selected monitor's pixel dimensions; the animation automatically adapts to 16:9, 21:9, 32:9, and other aspect ratios.
- Activate after 120 seconds without input attributed to the selected monitor.
- Mouse activity on the selected display dismisses the overlay.
- Space or Escape dismisses the overlay only when the foreground window belongs to the selected display. The matching key-down, repeats, and key-up are consumed.
- Activity on other displays must not reset the selected display's idle timer or dismiss the overlay.
- Dismissing the overlay leaves the background process running. Launching a second instance requests a clean exit.

## Input attribution

- Register generic mouse and keyboard Raw Input with `RIDEV_INPUTSINK`.
- Attribute mouse input using the cursor position relative to the selected monitor rectangle.
- Sample cursor position once per second as a low-cost fallback for pointing devices that do not emit conventional Raw Input mouse packets.
- Attribute keyboard activity to the monitor containing the foreground window. If a window spans displays, use cursor position as a best-effort tie-breaker. Windows does not associate a physical keyboard with a specific monitor.
- Install a temporary `WH_KEYBOARD_LL` hook only while the overlay is visible. It consumes Space and Escape only when the foreground window belongs to the selected monitor.

## Rendering and resource use

- Native Win32/GDI rendering; no external graphics engine or asset files.
- Use stock GDI brush/pen objects for particle drawing and a reusable animator state.
- Invalidate only the small old/new particle regions between frames; do not repaint the full display for every animation tick.
- No busy loop. The controller checks inactivity once per second; the animation timer runs at approximately 15 FPS only while visible.
- All particle positions and color intensities are bounded by the animation logic.

## OLED considerations

- The black background leaves most OLED subpixels off. The moving particles intentionally illuminate a very small area so users can tell the screensaver is active.
- The animation is a visual supplement, not a guarantee against burn-in. Keep the monitor's built-in panel-care features enabled.
- The overlay does not power down the monitor or its electronics. Use standby/display sleep for longer breaks.
