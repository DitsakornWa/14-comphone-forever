@echo off
REM One-time: allow inbound ComPhone port through Windows Firewall (run as Administrator)
netsh advfirewall firewall delete rule name=ComPhone >nul 2>&1
netsh advfirewall firewall add rule name=ComPhone dir=in action=allow protocol=TCP localport=8765 profile=any enable=yes
if errorlevel 1 (
  echo Failed. Right-click this file and choose "Run as administrator".
  pause
  exit /b 1
)
echo OK: Windows Firewall allows TCP 8765 for ComPhone.
pause
