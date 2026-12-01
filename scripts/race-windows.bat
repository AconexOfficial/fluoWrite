@echo off
setlocal EnableExtensions DisableDelayedExpansion

rem Usage: race-windows.bat ^<backend^|all^>
rem
rem Runs Go race tests in Linux Docker with a fixed package scope:
rem   backend  ./backend/...
rem   all      ./...
rem
rem Exit codes:
rem   0  Race tests passed.
rem   1  Invalid usage, repository setup, image build, or test failure.
rem   2  Docker CLI missing or Docker daemon unreachable.
rem
rem The image is reused, the source mount is read-only, and Go module/build
rem caches use Docker volumes. Docker is never started automatically.

set "RACE_IMAGE=fluowrite-local-race:go1.26.11"
set "SCRIPT_DIR=%~dp0"
set "RACE_PACKAGES="

if /i "%~1"=="backend" set "RACE_PACKAGES=./backend/..."
if /i "%~1"=="all" set "RACE_PACKAGES=./..."
if not defined RACE_PACKAGES goto usage
if not "%~3"=="" goto usage
if "%~2"=="" goto preflight
rem The full verifier already checked readiness with a timeout.
if /i "%~1"=="all" if "%~2"=="--docker-ready" goto run_tests
goto usage

:preflight
rem Docker preflight is the only failure path that returns 2.
where docker >nul 2>&1
if errorlevel 1 goto docker_cli_missing

docker info >nul 2>&1
if errorlevel 1 goto docker_unreachable

:run_tests
pushd "%SCRIPT_DIR%.." >nul 2>&1
if errorlevel 1 goto repo_root_failed

echo Building the Linux race-test image "%RACE_IMAGE%"...
docker build --quiet --tag "%RACE_IMAGE%" --file build/docker/Dockerfile.race build/docker
if errorlevel 1 goto build_failed

echo Running Go race tests %RACE_PACKAGES% in Linux Docker...
docker run --rm --mount "type=bind,source=%CD%,target=/source,readonly" --mount "type=volume,source=fluowrite-local-go-mod,target=/go/pkg/mod" --mount "type=volume,source=fluowrite-local-go-cache,target=/root/.cache/go-build" -w /source "%RACE_IMAGE%" go test -race %RACE_PACKAGES%
if errorlevel 1 goto test_failed

popd >nul 2>&1
exit /b 0

:usage
echo Usage: race-windows.bat ^<backend^|all^>
echo.
echo   backend  Run go test -race ./backend/... in Linux Docker.
echo   all      Run go test -race ./... in Linux Docker.
exit /b 1

:docker_cli_missing
echo.
echo Docker CLI not found on PATH. Install Docker Desktop, then try again.
echo This script does not start Docker automatically.
exit /b 2

:docker_unreachable
echo.
echo Docker daemon is not reachable. Start Docker Desktop, wait for it to finish starting, then try again.
echo Run "docker info" to see the current error. This script does not start Docker automatically.
exit /b 2

:repo_root_failed
echo.
echo Failed to enter the fluoWrite repository root from "%SCRIPT_DIR%..".
echo Run this script from a complete repository checkout and try again.
exit /b 1

:build_failed
popd >nul 2>&1
echo.
echo Failed to build the Linux race-test image "%RACE_IMAGE%".
echo Fix the Docker build error above and try again.
exit /b 1

:test_failed
popd >nul 2>&1
echo.
echo Go race tests failed ^(%RACE_PACKAGES%^).
echo Fix the failing tests above and try again.
exit /b 1
