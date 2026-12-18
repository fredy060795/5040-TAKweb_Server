@echo off
rem Removes the TAKweb Server background service. Your data stays in C:\ProgramData\TAKweb Server.
cd /d "%~dp0"
if exist "%~dp0takweb-server.exe" goto haveexe
echo takweb-server.exe is not in this folder - run Uninstall.bat from the folder of the downloaded program.
pause
exit /b 1
:haveexe
net session >nul 2>&1
if %errorlevel% neq 0 (
  echo Asking for administrator rights ...
  powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
  exit /b
)
"%~dp0takweb-server.exe" uninstall
echo.
pause
