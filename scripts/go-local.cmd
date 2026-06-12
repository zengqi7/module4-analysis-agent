@echo off
setlocal

set "SCRIPT_DIR=%~dp0"
for %%I in ("%SCRIPT_DIR%..") do set "PROJECT_ROOT=%%~fI"

set "GOCACHE=%PROJECT_ROOT%\.gocache"
set "GOMODCACHE=%PROJECT_ROOT%\.gomodcache"
set "GOFLAGS=-modcacherw"

if not exist "%GOCACHE%" mkdir "%GOCACHE%"
if not exist "%GOMODCACHE%" mkdir "%GOMODCACHE%"

go %*
exit /b %ERRORLEVEL%
