# A few safety notes

Use the release published by sudoclap in the project repository. It runs as a regular user. You never need to disable Defender or run it as administrator.

## Check the download

In Git Bash, open the extracted folder and run

```bash
sha256sum -c SHA256SUMS-v1.0.0.txt
```

Compare the EXE digest with the one published separately by the maintainer, when available. A checksum inside the ZIP only checks consistency. The binary is unsigned.

## Input and privacy

Windows sends background mouse and keyboard events so OLED Comet can tell which display is idle. The app clears its input buffer after each event. A temporary keyboard hook tries to block ordinary typing aimed at a covered window. Key state is kept until release or cleanup. Window focus and pointer position are estimates, especially for windows spanning displays.

Pausing stops input monitoring, the temporary keyboard hook and both idle and animation timers. The tray remains available. A timed pause keeps its resume timer. Pauses live only in memory. Manual only also releases Raw Input while the saver is hidden. A manual start temporarily enables input handling for dismissal.

The optional global shortcut stays registered with Windows while paused. It requires at least two of Ctrl, Alt and Shift with a letter, digit, F1–F11, Page Up, Page Down, Home or End. Alt combinations with F4 are excluded. Avoid Ctrl+Alt if your keyboard uses AltGr. An unavailable shortcut is reported. Other settings remain usable.

The overlay provides no access control. Lock Windows when leaving your desk. OLED Comet stores a version, display identity, timeout, animation, fullscreen preference and any shortcut you explicitly save. Exit stops the controller directly. A second launch requests status from the running app and returns.

If Windows declines to remove a hook, input registration or shortcut during use, Comet stops the controller and displays a short error notice. On a failed preferences write, it attempts to restore the old shortcut and reports if that combination has become unavailable.

## Fullscreen checks

When an automatic start is due, OLED Comet checks window handles and geometry on the selected screen. It checks window classes to exclude the desktop and taskbar. No screenshots, window titles, audio sessions or playback history are collected. The two input timestamps are held in memory.

## Display power

OLED Comet uses ReadProcessMemory on its own process to copy a 24-byte Windows display notification safely. It checks the setting identifier and size before acting. It never reads memory from another process or changes your power plan.

## Tray appearance

OLED Comet reads the Windows system color preference from the current user's Personalize key (SystemUsesLightTheme). In contrast mode it uses the Windows background color instead. It never writes registry values or samples the desktop. Theme changes do not alter your saved display.

## Reporting a problem

Use private vulnerability reporting on GitHub if enabled. Otherwise open an issue asking for a private contact. Leave sensitive details, configuration files and personal data out of public posts.
