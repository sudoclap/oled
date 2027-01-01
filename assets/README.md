# Orbit Comet

The application needs no asset files at runtime. Go links the checked-in Windows resource object automatically. The application icon (101) uses a transparent teal ring with a detached dot. Small frames use the tray geometry for legibility. Tray icons use separate, borderless artwork with transparent PNG frames at 16, 20, 24, 32, 48 and 64 pixels. The app icon also includes 128 and 256 pixels.

| Background | Resource IDs | Filename prefix |
| --- | --- | --- |
| Dark | 111–114 | dark- |
| Light | 121–124 | light- |
| Unknown | 131–134 | none |

Each group uses the same order of monitoring, active, paused and unavailable. The teal fallback uses the unprefixed files.

## Updating the artwork or version

Edit VERSION and REVISION in cmd/oled-comet for the About dialog and build output. Refresh the resource object when changing versions or artwork. Run the following in Git Bash from the project root using Go and the Go bin directory on PATH.

```bash
# Only after artwork changes, with Node, Inkscape and ImageMagick 6 (convert) on PATH
node tools/icons.mjs

# After artwork or version changes
go install github.com/tc-hib/go-winres@v0.3.3
version=$(tr -d '\r\n' < cmd/oled-comet/VERSION)
revision=$(tr -d '\r\n' < cmd/oled-comet/REVISION)
go-winres make --arch amd64 --in assets/windows.json --out cmd/oled-comet/rsrc --file-version "$version.$revision" --product-version "$version"
```

The tool is build-only. Check the version in Windows file properties and commit the regenerated ICO files and cmd/oled-comet/rsrc_windows_amd64.syso with the source. Keep the resource groups in sync with status.go and windows.json.
