# OLED Comet — Technical Specification

## Source map

The [application](../cmd/oled-comet) is one Go package. Start with `main_windows.go` for the message loop, `controls_windows.go` for activation and `session_windows.go` for shutdown. Files ending in `_windows.go` call Windows APIs. The idle, display, shortcut and rendering rules have portable tests alongside the code.

## Target

- Windows 11 x64.
- Go 1.27 or later; standard library only.
- Executable: `OLED-Comet.exe`.
- No installer, autostart configuration, network access, telemetry, services, registry writes, or third-party modules.

## Display selection

- Enumerate active display paths with `GetDisplayConfigBufferSizes` and `QueryDisplayConfig`.
- Retrieve GDI source names and monitor friendly names/device paths with `DisplayConfigGetDeviceInfo`.
- Correlate GDI source names with `HMONITOR` handles and physical-pixel rectangles from `EnumDisplayMonitors` and `GetMonitorInfoW`.
- Use a native modeless dialog with a scrollable list. List numbers are local to OLED Comet. Only **Use display** commits a choice.
- On first run, let the user identify a candidate with a temporary visual marker and explicitly select it.
- Persist the selected monitor identity in `%LOCALAPPDATA%\OLED Comet\config.json`.
- Prefer the monitor device path as the identity key. If unavailable, fall back to EDID identifiers plus the GDI source name, then to the GDI name alone. Require explicit selection for both fallback types after startup or a layout change.
- If the saved identity is unavailable or ambiguous, ask the user to select again. Never silently fall back to the primary display or another monitor.
- Exclude paths sharing an adapter and source ID. Recheck eligibility, monitor handle and bounds before activation. If all outputs are mirrored, explain how to switch to Extend.

## Screensaver behavior

- Show a borderless, topmost, non-activating overlay over the selected monitor only.
- Use RGB(0, 0, 0) as the background.
- Orbit Comets uses an open ring, a satellite and three broken lines. Keep one teal comet and three distinct accents. Trails reach 69–117 pixels behind the center at 1440 pixels on the short edge.
- Cap each channel at 64/255. This limit applies to pixel values. Actual panel luminance varies. Show teal immediately, fade in companions over 1.5–2.5 seconds and fade each comet out over 2.5–4 seconds.
- Vary curvature slowly. After 24–45 seconds of simulated age, pick a fresh position, favoring distance from active comets and the previous spawn across seams.
- Wrap at edges and corners. Split damage into local rectangles before painting. Measure elapsed time and cap motion at 125 ms per frame after stalls.
- Run Orbit Comets at approximately 15 FPS. Blackout uses no animator, raster tile or animation timer. Stop the animation timer on dismissal.
- Coordinates and trail lengths are derived from the selected display's pixel dimensions. No fixed aspect-ratio layout is used.
- Use monotonic timestamps for the selected display and recent input anywhere. Check once per second. After 120 seconds without target input, activate if relevant input occurred within the last 30 seconds. At 300 seconds of target inactivity, recent input is no longer required.
- With fullscreen awareness enabled, at automatic activation only, check the center and four quadrant centers of the target. Require a majority for one top-level window with visible frame and client dimensions matching the entire monitor. Ignore shell desktop classes, minimized and cloaked windows. A missing match permits activation. Geometry cannot distinguish every borderless window or exclusive game.
- While blocked, show Fullscreen detected and check again every five seconds. Restart the chosen delay on detected exit. A fullscreen session that ends before a check is not tracked. Manual start bypasses this test but still requires a valid target and an available session.
- Standard volume and media keys (VK 0xAD–0xB3) pass through without affecting either timestamp. No audio session inspection.
- Mouse activity on the selected display dismisses the overlay. If a manual start occurs with the pointer already on the target, ignore movement under six pixels per axis from that origin and the menu release. A new press, wheel event or movement of six pixels on either axis wakes immediately. Leaving the target disarms this guard.
- Escape dismisses the overlay when the foreground window is attributed to the selected display. Its key-down, repeats, and key-up are consumed.
- Space does not dismiss the overlay. It is treated as ordinary input and consumed while the selected display is covered, preventing accidental activation or text entry in the obscured application.
- While the overlay is visible, ordinary keys directed to an application on the selected display are consumed so they cannot reach the obscured application. Common navigation combinations (Alt+Tab, Alt+Esc, Ctrl+Esc, and Windows-key shortcuts) are passed through.
- Input filtering is best effort. The overlay never locks Windows.
- Keyboard input directed to a window on another display is passed through.
- Activity on other displays must not reset the selected display's idle timer or dismiss the overlay.

## Input attribution

- Register generic mouse and keyboard Raw Input with `RIDEV_INPUTSINK`.
- Attribute mouse input using the current cursor position relative to the selected monitor rectangle.
- Sample cursor position once per second as a low-cost fallback for pointing devices that do not emit conventional Raw Input mouse packets.
- Attribute keyboard activity to the monitor containing the foreground window. Use DWM extended frame bounds with GetWindowRect as fallback. Ignore minimized windows and the hidden controller. Track left and right modifiers separately. Attribute at least 55% overlap to the selected display and at most 45% elsewhere. Use the pointer between these thresholds. Windows does not associate a physical keyboard with a specific monitor.
- Install a temporary `WH_KEYBOARD_LL` hook when showing the overlay. Stop the animation timer on dismissal. Keep its callback short. Do not query `GetAsyncKeyState` from the low-level hook callback.
- Track suppressed key-down events and consume their matching repeats and key-up events so no unmatched key events leak to the foreground application.

## Session lifecycle

- Register for the current Windows session only. If registration fails, show an error and exit.
- Track lock, disconnection and suspend separately. On the first pause, stop the idle and animation timers, dismiss the overlay, release the hook and unregister Raw Input. Clear the raw event buffer after every event and during cleanup.
- Resume only after all pause reasons clear. Refresh the display list and reset the idle period. Ask again if the stored device path cannot be matched.
- Use kernel32 to resolve the Windows system directory and load the remaining app DLLs by absolute path.
- Pause for lock, disconnect, suspend and session display-off notifications. Wait for all reasons to clear before checking the display again. Keep manual pause independent.
- Register for GUID_SESSION_DISPLAY_STATUS when available. Dimming allows animation. If registration fails, lock and suspend handling remain available. Windows controls sleep and display power.

## Rendering and resource use

- Native Win32/GDI rendering; no external graphics engine or asset files.
- Reuse a fixed-size animator and a small, fixed number of comet states; target zero allocations per portable render step.
- Render into a reusable 32-bit top-down tile. Transfer each tile with SetDIBitsToDevice. Keep the pixel with higher weighted RGB luma at crossings.
- Invalidate only the small old/new comet regions between frames; do not repaint the full display on every animation tick.
- No busy loop. The controller checks inactivity once per second; the animation timer runs at approximately 15 FPS only while visible.
- Target less than 0.25% lit area on tested displays. The portable suite checks non-black pixels in sampled frames. The opt-in one- or eight-hour test counts overlapping pixels once per frame and tracks exposure at 3440 × 1440.

## OLED considerations

- The black background leaves most OLED subpixels off. The small moving comets intentionally illuminate a limited area so users can tell the screensaver is active.
- Low brightness, limited illuminated area, and movement reduce unnecessary static exposure; they do not guarantee against burn-in.
- Keep the monitor's built-in panel-care features enabled. Use standby/display sleep for longer breaks.
- The overlay does not power down the monitor or its electronics.

## Configuration and local data

- Store the versioned configuration at `%LOCALAPPDATA%\OLED Comet\config.json`.
- Limit input to 16 KiB of UTF-8 JSON. Write schema 2. Accept older or missing versions in this directory with defaults for missing fields. Leave the old OLED directory alone. Reject unknown fields, trailing values and invalid display identifiers. Store version, monitor identity, idle_timeout, animation, respect_fullscreen and optionally hotkey.
- Write updates to a temporary file in the same directory, flush and close it, then rename it over the previous file.
- Do not store input history, logs, cache, or telemetry.
- If a configuration file is malformed or newer than the application supports, show an error and do not overwrite it automatically.

## Application lifecycle and visibility

- Enforce one controller instance with a named Windows mutex.
- Show the welcome dialog after initial selection. On a saved launch, display a non-activating four-second notice on the selected screen.
- Start now rechecks the display identity, geometry and handle using the automatic activation path. Dismiss restarts the idle period.
- Keep manual pause in memory, separate from session state. Stop automatic tracking during pause or display selection. A manual overlay temporarily tracks input for dismissal. Preserve a manual pause across display changes. Resume revalidates the target.
- Recheck the chosen candidate before saving. Cancel leaves the file alone. Restore a previous overlay on cancellation if still eligible. Cancel on initial setup exits. Cancel without an available target leaves the tray waiting for a display.
- Show the current display, resolution and state in the tray menu. Use the embedded Orbit Comet icons for monitoring, active, paused and unavailable states.
- Offer Start now or Dismiss, Pause or Resume, Settings, Change display..., About and Exit according to state. Double-click opens About.
- Read SystemUsesLightTheme on startup and refresh on Windows settings, contrast, theme, DPI and taskbar creation events. Use the window background color in contrast mode and solid teal when the preference is unknown. Custom accent colors may differ from this estimate.
- Keep the file and picker icon separate from the four adaptive tray symbols. Request the taskbar's small icon size and fall back to system metrics when unavailable.
- Restore the icon after Explorer restarts. If a shell update fails, try the alternate add or modify operation with the same ID, then retry once per second for ten ticks. Stop monitoring and show an error if recovery fails. Close after the dialog is dismissed. Initial registration failure goes directly to the error dialog.
- No autostart entry is created. The controller runs only after the user launches the executable.
- Exit starts cleanup directly. No confirmation dialog or child process is needed. A failed controller window destruction explicitly ends the message loop.
- A second launch posts a status request to the existing controller and returns. A four-second banner shows the current state without resetting the idle deadline. Repeated requests replace the banner. During setup the open picker is brought forward. While locked, status requests are ignored.
- A close request dismisses the overlay. Unexpected destruction clears its handle before dismissal so the next start can recreate it. Failed input removal during use stops further processing and requests controller shutdown. A timed notice follows cleanup.
- Shutdown removes the tray icon, stops controller/animation/identification timers, unregisters Raw Input, removes the temporary keyboard hook, hides and destroys overlay/selector/identification/controller windows, and releases GDI brushes.
- The only persistent application file is `%LOCALAPPDATA%\OLED Comet\config.json` (user configuration directory fallback if LOCALAPPDATA is unavailable). A temporary `.config-*.tmp` file may exist during an update and is removed on normal completion; a forced process termination during a write may leave such a temporary file.

## Settings

- Defaults are Automatic (2–5 min), Orbit Comets, fullscreen awareness on and no shortcut. The stored timeout key remains `adaptive` for compatibility. Fixed delays of 1, 2, 5, 10 and 15 minutes ignore activity elsewhere. Manual only disables the idle timer and Raw Input while hidden.
- Pause for 15, 30 or 60 minutes or indefinitely. Compare the deadline against GetTickCount64 after sleep. Expiry starts a fresh delay when eligible. Dismissal of a manual overlay preserves any remaining pause.
- Register an optional global toggle via RegisterHotKey with MOD_NOREPEAT. Reserve a replacement before writing. Keep the old binding on a registration conflict. On a save failure release the replacement and attempt to restore the previous binding. Report any rollback failure. Release on disable or shutdown. See [shortcut rules](../SECURITY.md).
- Changing displays preserves settings. Restoring defaults preserves the chosen display and any current pause. v0.1.11 shares the application identity and configuration with v1.0.0. Builds through v0.1.10 used a different mutex and directory. Exit previous builds before upgrading.
