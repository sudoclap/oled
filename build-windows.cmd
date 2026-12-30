@echo off
setlocal
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

go test ./...
if errorlevel 1 exit /b %errorlevel%

go vet ./...
if errorlevel 1 exit /b %errorlevel%

go build -trimpath -buildvcs=false -ldflags "-s -w -H=windowsgui" -o OLED-m1-idler.exe .
if errorlevel 1 exit /b %errorlevel%

echo Built OLED-m1-idler.exe
