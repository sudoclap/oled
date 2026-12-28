# OLED Idle Saver — implementation specification

## Fixed user requirements

- OS: Windows 11 x64.
- OLED: Windows display device `\\.\DISPLAY1` only.
- Other displays must not be covered or otherwise modified.
- Pure-black full-screen overlay; no border, frame, logo, clock, text, fixed graphic, or animation.
- Launch manually by running a standalone EXE.
- No automatic Windows startup configuration.
- No network access, telemetry, ads, or external runtime dependencies.
- Low CPU use; event-driven Win32 message loop and a 1-second timer.
- Two-minute target-display idle timeout, starting when the program launches.
- Mouse activity on DISPLAY1 dismisses the overlay.
- Space/Escape dismisses it when the foreground window is on DISPLAY1.
- Input on DISPLAY2 must neither reset DISPLAY1's idle timer nor dismiss the active overlay.
- Dismissing the overlay does not terminate the background process.
- A second launch of the EXE toggles the existing process off.

## Technical choices

- `RegisterRawInputDevices` with `RIDEV_INPUTSINK` receives background mouse and keyboard input without activating the hidden controller window.
- `GetRawInputData` reads the input events from a reusable fixed-size buffer.
- `GetCursorPos` maps mouse events to the target monitor rectangle; a 1-second cursor sample is also used as a fallback for touchpads/pointing devices that do not emit standard Raw Input mouse packets.
- `GetForegroundWindow` + `MonitorFromWindow` maps keyboard input to the monitor containing the foreground window; if the window spans displays, cursor position breaks the tie.
- `EnumDisplayMonitors` + `GetMonitorInfoW` (`MONITORINFOEX`) locates the exact device name `\\.\DISPLAY1` and its physical screen rectangle.
- `SetThreadDpiAwarenessContext(PER_MONITOR_AWARE_V2)` keeps screen coordinates correct across mixed-DPI monitors.
- `GetTickCount64` provides a monotonic idle timer. It is reset only by input attributed to DISPLAY1.
- The visible window uses `WS_POPUP | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE` and paints RGB(0,0,0).
- A 1-second Win32 timer replaces busy polling.

## Safe-failure behaviour

- If DISPLAY1 cannot be found, no other monitor is selected.
- If raw-input registration fails, the overlay is never shown.
- On display-topology changes, the overlay is hidden and the target monitor is re-enumerated.

## Future extension points

- Make target display configurable by device ID or EDID identity.
- Support DISPLAY2 or all displays through a list of target monitor handles/rectangles.
- Add a small optional configuration file for timeout and target selection.
- Add a tray icon only if a visible pause/quit control is desired.
