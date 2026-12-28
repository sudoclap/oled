# OLED

 ____  _   _ ____   ___   ____ _        _    ____  
/ ___|| | | |  _ \ / _ \ / ___| |      / \  |  _ \ 
\___ \| | | | | | | | | | |   | |     / _ \ | |_) |
 ___) | |_| | |_| | |_| | |___| |___ / ___ \|  __/ 
|____/ \___/|____/ \___/ \____|_____/_/   \_\_|    


A small OLED anti-die util for Win 11.

OLED turns `\\.\DISPLAY1` black after two mins of inactivity on that display. Activity on other monitors does not reset the timer or wake the OLED.

## Usage

1. Download `OLED.exe` from **Releases**.
2. Make sure Windows identifies your OLED as `\\.\DISPLAY1`.
3. Run the executable. The idle timer starts when the app launches.

The overlay is pure black, with no text, border, or animation. Mouse activity on `DISPLAY1`, or **Space** / **Esc** while a window on that display is focused, dismisses it. The app remains running in the background.

Press **Ctrl + Alt + Shift + Q** while the overlay is visible to quit. Running the executable again also closes the existing instance.

> Windows may renumber displays when monitors are reconnected or display settings change. OLED exits rather than selecting a different display if `DISPLAY1` is not found.

## Build

Requires Go 1.22+ on Windows x64. No third-party Go modules are used.

```bat
build-windows.cmd
```

Run the logic tests with:

```bash
go test ./...
```

## Configuration

Edit `targetDisplay` or `idleThresholdMs` in `main_windows.go`, then rebuild.

## Privacy

No network access, telemetry, installer, service, registry changes, or Windows autostart configuration.

## License

[MIT](LICENSE)
