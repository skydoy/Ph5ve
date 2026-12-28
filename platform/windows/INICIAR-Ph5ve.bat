@echo off
setlocal
cd /d "%~dp0"

if not exist "ph5ve.exe" (
  echo [error] ph5ve.exe was not found in this folder.
  pause
  exit /b 1
)

net session >nul 2>&1
if %errorlevel%==0 (
  "ph5ve.exe" %*
  pause
  exit /b %errorlevel%
)

echo Requesting administrator permissions for ports 53 and 443...
powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%cd%\ph5ve.exe' -ArgumentList '%*' -Verb RunAs"
if errorlevel 1 (
  echo.
  echo Could not start as administrator.
  echo Right-click this file and choose "Run as administrator".
  echo.
  echo Alternative without admin (use PS5 at https://IP:8443 and export firewall rules for the router):
  echo   ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0
  pause
  exit /b 1
)
exit /b 0
