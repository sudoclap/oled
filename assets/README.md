# Orbit Comet

The application needs no asset files at runtime. Go links the checked-in Windows resource object automatically. The four ICO files contain transparent PNG frames for 16, 20, 24, 32, 48 and 64 pixels. The app icon also includes 128 and 256 pixels. A light keyline keeps the navy ring visible on dark taskbars.

## Updating the artwork or version

Edit the root VERSION and REVISION files for the About dialog and build output. Refresh the resource object when changing versions or artwork. Run the following in Git Bash from the project root using Go and the Go bin directory on PATH.

```bash
# Only after artwork changes, with Node and Inkscape on PATH
node assets/icons.mjs

# After artwork or version changes
go install github.com/tc-hib/go-winres@v0.3.3
version=$(tr -d '\r\n' < VERSION)
revision=$(tr -d '\r\n' < REVISION)
go-winres make --arch amd64 --in assets/windows.json --file-version "$version.$revision" --product-version "$version"
```

The tool is build-only. Check the version in Windows file properties and commit the regenerated ICO files and rsrc_windows_amd64.syso with the source. Keep icon IDs 101 through 104 in sync with controls_windows.go.
