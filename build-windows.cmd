@echo off
setlocal
cd /d "%~dp0"
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
set "GOTOOLCHAIN=local"
set "EXE=OLED-Comet.exe"
set /p "VERSION="<cmd\oled-comet\VERSION || exit /b 1
set /p "REVISION="<cmd\oled-comet\REVISION || exit /b 1
set "SUMS=SHA256SUMS-v%VERSION%.txt"

go version || exit /b 1
go test -count=1 ./... || exit /b 1
go vet ./... || exit /b 1
if /i "%~1"=="release" (
    govulncheck ./... || exit /b 1
)
go build -trimpath -buildvcs=false -ldflags "-s -w -H=windowsgui" -o "%EXE%" ./cmd/oled-comet || exit /b 1
for %%F in ("%EXE%") do if %%~zF GEQ 5000000 (
    echo OLED Comet exceeds the size budget. Keep the EXE below 5 MB.
    exit /b 1
)
if /i "%~1"=="release" (
    govulncheck -mode=binary "%EXE%" || exit /b 1
)
powershell.exe -NoProfile -NonInteractive -Command "$ErrorActionPreference='Stop'; $hash=(Get-FileHash -Algorithm SHA256 -LiteralPath $env:EXE).Hash.ToLowerInvariant(); Set-Content -LiteralPath $env:SUMS -Encoding ASCII -Value ($hash+'  '+$env:EXE)" || exit /b 1
echo Built %EXE% and %SUMS%
