@echo off
setlocal EnableExtensions EnableDelayedExpansion

rem Usage: test.bat [--race ^| --no-race] [--pause ^| --no-pause]

set "SHOULD_PAUSE=0"
set "PAUSE_CHOICE=ask"
set "RACE_CHOICE=ask"
set "GO_RACE=0"
set "SCRIPT_DIR=%~dp0"

:parse_args
if "%~1"=="" goto args_done
if /i "%~1"=="--no-pause" (
    set "PAUSE_CHOICE=never"
) else if /i "%~1"=="--pause" (
    set "PAUSE_CHOICE=always"
) else if /i "%~1"=="--race" (
    set "RACE_CHOICE=race"
) else if /i "%~1"=="--no-race" (
    set "RACE_CHOICE=standard"
)
shift
goto parse_args

:args_done
if "!PAUSE_CHOICE!"=="always" (
    set "SHOULD_PAUSE=1"
) else if "!PAUSE_CHOICE!"=="ask" (
    echo(!CMDCMDLINE!| findstr /i /c:"/c \"\"" >nul 2>&1
    if not errorlevel 1 set "SHOULD_PAUSE=1"
)
if "!RACE_CHOICE!"=="race" set "GO_RACE=1"

pushd "%SCRIPT_DIR%.." >nul 2>&1
if errorlevel 1 (
    echo Failed to switch to the fluoWrite repository root.
    if "!SHOULD_PAUSE!"=="1" (
        echo.
        pause
    )
    exit /b 1
)

where go >nul 2>&1
if errorlevel 1 (
    echo go CLI not found on PATH. Install Go and try again.
    popd >nul 2>&1
    if "!SHOULD_PAUSE!"=="1" (
        echo.
        pause
    )
    exit /b 1
)

where npm >nul 2>&1
if errorlevel 1 (
    echo npm CLI not found on PATH. Install Node.js and try again.
    popd >nul 2>&1
    if "!SHOULD_PAUSE!"=="1" (
        echo.
        pause
    )
    exit /b 1
)

set "GO_EXIT=0"
set "FE_EXIT=0"
set "GO_STATUS=SKIPPED"
set "GO_COV=n/a"
set "GO_HTML_REPORT=not generated"
set "FE_STATUS=FAIL"
set "FE_HTML_REPORT=not generated"

echo ============================================================
echo   fluoWrite Test Suite ^& Coverage
echo ============================================================
echo.
echo [1/2] Backend ^(Go^) - ./backend/...
echo ------------------------------------------------------------

set "HAS_GO_PKGS=0"
for /f "delims=" %%P in ('go list ./backend/... 2^>nul') do set "HAS_GO_PKGS=1"

if "!HAS_GO_PKGS!"=="0" (
    echo No Go packages found under ./backend/... yet ^(skipped^).
    set "GO_STATUS=SKIPPED (no Go packages yet)"
    set "GO_EXIT=0"
) else (
    if "!RACE_CHOICE!"=="ask" if not "!PAUSE_CHOICE!"=="never" (
        echo.
        echo Backend test mode:
        echo   [1] Standard ^(default^)
        echo   [2] Race detector ^(Linux Docker^)
        set "RACE_ANSWER="
        set /p "RACE_ANSWER=Select 1 or 2 [1]: "
        if "!RACE_ANSWER!"=="2" set "GO_RACE=1"
        echo.
    )
    if "!GO_RACE!"=="1" (
        call :run_race_tests
        set "GO_EXIT=!ERRORLEVEL!"
    ) else (
        go test -coverprofile=backend-coverage.out ./backend/...
        set "GO_EXIT=!ERRORLEVEL!"
    )
    if "!GO_EXIT!"=="0" (
        set "GO_STATUS=PASS"
    ) else if "!GO_STATUS!"=="SKIPPED" (
        set "GO_STATUS=FAIL"
    )
    if "!GO_RACE!"=="1" (
        set "GO_COV=n/a (race mode)"
    ) else if exist "backend-coverage.out" (
        echo.
        echo Backend coverage by function:
        go tool cover -func=backend-coverage.out
        for /f "tokens=1,2,3" %%A in ('go tool cover -func^=backend-coverage.out 2^>nul ^| findstr /b /c:"total:"') do set "GO_COV=%%C"
        go tool cover -html=backend-coverage.out -o backend-coverage.html >nul 2>&1
        if exist "backend-coverage.html" set "GO_HTML_REPORT=backend-coverage.html"
    )
)

echo.
echo [2/2] Frontend ^(Vitest^) - frontend/
echo ------------------------------------------------------------

call npm --prefix frontend run test:coverage
set "FE_EXIT=!ERRORLEVEL!"
if "!FE_EXIT!"=="0" (
    set "FE_STATUS=PASS"
) else (
    set "FE_STATUS=FAIL"
)
if exist "frontend\coverage\index.html" set "FE_HTML_REPORT=frontend/coverage/index.html"

set "OVERALL_EXIT=0"
if not "!GO_EXIT!"=="0" set "OVERALL_EXIT=1"
if not "!FE_EXIT!"=="0" set "OVERALL_EXIT=1"
if "!OVERALL_EXIT!"=="0" (
    set "OVERALL_STATUS=PASS"
) else (
    set "OVERALL_STATUS=FAIL"
)

echo.
echo ============================================================
echo   Test Suite Overview
echo ============================================================
echo   Backend ^(Go^):       !GO_STATUS!  ^(coverage: !GO_COV!^)
echo   Backend HTML:       !GO_HTML_REPORT!
echo   Frontend ^(Vitest^):  !FE_STATUS!  ^(see V8 table above^)
echo   Frontend HTML:      !FE_HTML_REPORT!
echo ------------------------------------------------------------
echo   Overall Result:     !OVERALL_STATUS!
echo ============================================================

popd >nul 2>&1
if "!SHOULD_PAUSE!"=="1" (
    echo.
    pause
)
exit /b !OVERALL_EXIT!

:run_race_tests
where docker >nul 2>&1
if errorlevel 1 (
    echo Docker CLI not found. Install Docker Desktop and try again.
    set "GO_STATUS=FAIL (Docker CLI missing)"
    exit /b 1
)
docker info >nul 2>&1
if errorlevel 1 (
    echo Docker Desktop is not running. Start Docker Desktop and try again.
    set "GO_STATUS=FAIL (Docker not running)"
    exit /b 1
)
echo Running backend tests with the race detector in Linux Docker...
set "RACE_IMAGE=fluowrite-local-race:go1.26.11"
docker build --quiet --tag "!RACE_IMAGE!" --file build/docker/Dockerfile.race build/docker
if errorlevel 1 (
    echo Failed to build the backend race-test image.
    set "GO_STATUS=FAIL (race image build failed)"
    exit /b 1
)
docker run --rm --mount "type=bind,source=%CD%,target=/source,readonly" --mount "type=volume,source=fluowrite-local-go-mod,target=/go/pkg/mod" --mount "type=volume,source=fluowrite-local-go-cache,target=/root/.cache/go-build" -w /source "!RACE_IMAGE!" go test -race ./backend/...
exit /b %ERRORLEVEL%
