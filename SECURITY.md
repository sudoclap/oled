# A few safety notes

Download OLED from [GitHub Releases](https://github.com/sudoclap/oled/releases). It runs as a regular user. You never need to disable Defender or run it as administrator.

## Check the download

In Git Bash, open the extracted folder and run

```bash
sha256sum -c SHA256SUMS-v0.1.10-r1.txt
```

Compare the EXE digest with the one published separately by the maintainer, when available. A checksum inside the ZIP only checks consistency. The binary is unsigned.

## Input and privacy

Windows sends background mouse and keyboard events so OLED can tell which display is idle. The app clears its input buffer after each event. A temporary keyboard hook tries to block ordinary typing aimed at a covered window. Key state is kept until release or cleanup. Window focus and pointer position are estimates, especially for windows spanning displays.

Pausing stops input monitoring, the temporary keyboard hook and both idle and animation timers. The tray remains available. Manual pause is kept in memory only.

The overlay provides no access control. Lock Windows when leaving your desk. OLED stores only the display identity and config version. An exit helper briefly runs the same EXE to verify that monitoring has stopped.

## Fullscreen checks

When an automatic start is due, OLED checks window handles and geometry on the selected screen. It checks window classes to exclude the desktop and taskbar. No screenshots, window titles, audio sessions or playback history are collected. The two input timestamps are held in memory.

## Display power

OLED uses ReadProcessMemory on its own process to copy a 24-byte Windows display notification safely. It checks the setting identifier and size before acting. It never reads memory from another process or changes your power plan.

## Tray appearance

OLED reads the Windows system color preference from the current user's Personalize key (SystemUsesLightTheme). In contrast mode it uses the Windows background color instead. It never writes registry values or samples the desktop. Theme changes do not alter your saved display.

## Reporting a problem

Use private vulnerability reporting on GitHub if enabled. Otherwise open an issue asking for a private contact. Leave sensitive details, configuration files and personal data out of public posts.
