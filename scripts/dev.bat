@echo off
setlocal

pushd "%~dp0.." >nul 2>&1
if errorlevel 1 (
    echo Failed to switch to the Fluowrite repository root.
    pause
    exit /b 1
)

where wails3 >nul 2>&1
if errorlevel 1 (
    echo wails3 CLI not found on PATH. Install Wails v3 and try again.
    popd >nul 2>&1
    pause
    exit /b 1
)

wails3 dev %*
set "EXIT_CODE=%ERRORLEVEL%"

popd >nul 2>&1

if not "%EXIT_CODE%"=="0" (
    echo.
    echo Fluowrite exited with code %EXIT_CODE%.
    pause
)

exit /b %EXIT_CODE%
