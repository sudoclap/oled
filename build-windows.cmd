@echo off
setlocal
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-s -w -H=windowsgui" -o OLED-Idle-Saver.exe .
if errorlevel 1 exit /b %errorlevel%
echo Built OLED-Idle-Saver.exe
