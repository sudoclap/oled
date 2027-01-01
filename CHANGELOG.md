# Changelog

## v1.0.0 — First public release

- Label the default timeout Automatic (2–5 min) and shorten tray commands.
- Exit directly from the tray. Running the EXE again requests the current status.
- Keep using the display and preferences saved by v0.1.11. Exit any earlier build before upgrading.
- Recover when the screensaver window closes unexpectedly.
- Check Windows input and shortcut cleanup. Stop the controller on an unresolved removal error.
- Restore the previous shortcut after a failed save when Windows allows it.
- Skip unnecessary window queries for media and navigation keys.
- Group the Go source, tests and embedded Windows resources under `cmd/oled-comet`.

## v0.1.11 — OLED Comet

- Rename the executable and isolate settings from earlier private builds. Pick a display once on upgrade.
- Add fixed timeouts, Manual only, optional fullscreen detection, timed pauses and a global toggle shortcut.
- Add Blackout and keep the brighter pixel where comets cross.
- Scale display markers and notices, clear hidden color in transparent icon pixels and check duplicate monitor paths before restoring a selection.

## v0.1.10 — Adaptive Idle & Fullscreen Awareness

- Start after two minutes when working elsewhere or five minutes when the desktop is quiet.
- Delay automatic starts during detected fullscreen on the selected display. Show the reason in the tray and keep manual start available.
- Pass standard media keys through without resetting the countdown.
- Remove the white outline from the file icon. Keep tray themes and Orbit Vector motion unchanged.
- Reuse scratch storage for input and drawing calls. Reject ambiguous display identities during automatic restoration.

## v0.1.9 (revision 3) — Motion, Power & Polish

- Give the comets an open Orbit ring and three segmented trails. Carry them across edges and corners.
- Show the teal comet immediately. Vary turns and fades, and limit jumps after delays.
- Pause monitoring when Windows reports the session display off. Preserve manual pause across wake.
- Add a short illustrated demo and tests for seam continuity, exposure and power transitions.

## v0.1.9 (revision 2) — Visual Polish & Stabilization

- Match the tray ring to the Windows system theme. Keep the file icon unchanged and use teal if Windows gives no preference.
- Load a fresh icon at the taskbar size and release it after sending it to the shell.
- Retry failed tray updates for up to ten timer ticks. If the icon cannot be restored, stop monitoring and explain why.
- Share status and timeout text between the tray and dialogs. Keep the comets, timer, input behavior and saved settings unchanged.

## v0.1.9 — Ambient Comets Refined

- Give the teal Orbit comet a larger head, a small gap and a curved, tapered trail.
- Vary depth and speed across four comets. Fade near the edges and keep the rest of the screen black.
- Reuse one pixel buffer for local updates. Add tests for trail shape, overlaps, pixel coverage and allocations.
- Keep the same controls, saved display and two-minute timeout.

## v0.1.8 (revision 2)

- Select a display from a scrollable Windows dialog with keyboard navigation.
- Query the pointer for keyboard routing only on near-even splits. Track left and right modifiers independently.
- Share exit verification and keep display bounds and handle in one place.
- Add a native dialog test, manual Windows workflow and optional local measurement script.
- Keep the saved configuration, EXE name, two-minute timer and animation unchanged.

## v0.1.8

- Start or dismiss the screensaver from the tray. Pause and resume without quitting.
- Switch displays with Identify, Use display and Cancel. Keep existing display preferences.
- Add Orbit Comet icons, EXE metadata, About OLED and a brief startup notice on saved launches.
- Ignore tiny pointer movements at manual start on the selected display.
- Keep the two-minute timeout, keyboard policy and four-comet animation.

## v0.1.7

- Pause on lock, session disconnect and sleep. Recheck the display and restart the idle period on return.
- Clear raw event data after handling and release input registrations during pauses and shutdown.
- Read Windows libraries from the system directory. Validate saved display choices and cap configuration reads at 16 KiB.
- Update the Go toolchain, generate SHA-256 checksums and add release-time vulnerability checks.
- Keep the existing two-minute timeout, wake controls and four comets.

## v0.1.6

- Use visible foreground window bounds when available. Only near-even splits use the pointer to attribute keyboard input.
- Exclude mirrored display paths and recheck the selected display before activation. Require confirmation for fallback identifiers.
- Report missing displays and paused monitoring in the tray.
- Default exit prompts to No. Close the verified success notice after four seconds and allow tray exit if verification cannot start.
- Expand regression tests for display boundaries, source identity and status. Keep the existing animation and two-minute timeout.

## v0.1.5

- Removed Space as a default wake key. Escape is now the only keyboard wake key.
- Space is treated as ordinary input and suppressed while the selected display is covered, preventing accidental dismissal and input leakage to the obscured application.
- Updated README, technical specification, and manual test guidance to match the behavior.

## v0.1.4

- Replaced the three-point activity indicator with four ambient comets, each using a short, dim, one-pixel fading trail.
- Added a conservative geometric estimate and tests for the animation's illuminated pixel footprint.
- Kept the pure-black background, muted palette, randomized movement, 15 FPS update rate, and small-region invalidation.
- Added a temporary keyboard shield while the overlay is visible. Space and Escape dismiss the overlay; ordinary keys aimed at the selected display are prevented from reaching the obscured application.
- Preserved common Windows navigation shortcuts and keyboard input directed to other displays.
- Improved foreground-window attribution for windows that span multiple monitors.
- Added a named Windows mutex to prevent concurrent controller instances.
- Restored the notification-area icon after Windows Explorer restarts.
- Added a version field to the local configuration and atomic configuration replacement.
- Split input, overlay rendering, and display-picker code into focused Windows-specific files.
- Expanded tests for keyboard policy, spanning-window attribution, config migration, atomic writes, comet movement, display formats, and animation bounds.
- Updated README, technical specification, and manual Windows test guidance.

## v0.1.3

- Added a startup confirmation that explains the selected display, idle timeout, and background behavior.
- Added a Windows system tray icon with live `Monitoring` / `Screensaver active` status.
- Added tray actions to show status and exit the application.
- Changed second-launch behavior to request shutdown, wait for the controller process to terminate, and then show an explicit confirmation.
- Added a verified tray-exit flow using a short-lived confirmation helper. It reports success only after Windows signals that the controller process has exited.
- Expanded cleanup to remove the tray icon, stop timers, unregister Raw Input, remove the keyboard hook, destroy windows, and release GDI objects.
- Documented the single persistent user file: `%LOCALAPPDATA%\OLED\config.json`.

## v0.1.2

- Replaced the hard-coded `\\.\DISPLAY1` target with active display-path enumeration.
- Added first-run monitor selection with a temporary visual identification marker.
- Persisted the selected monitor identity per user and re-prompted when it is unavailable.
- Added three dim, randomly positioned ambient particles on a pure-black background.
- Added slow particle movement, soft fade-in/fade-out, random respawn, and aspect-ratio-independent positioning.
- Limited animation updates to approximately 15 FPS while the overlay is visible.
- Updated documentation and added animation/display-structure tests.
