@echo off
REM Log Sniper Build Script for Windows
REM Runs the release builder to create platform binaries

echo 🔨 Log Sniper Build Script
echo ==========================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo ❌ Go is not installed. Please install Go 1.21 or later.
    exit /b 1
)

REM Show Go version
go version
echo.

REM Run the builder
echo Running release builder...
cd builder
go run release.go

echo.
echo ✅ Build complete!
echo 📦 Check the dist\ folder for binaries
pause
