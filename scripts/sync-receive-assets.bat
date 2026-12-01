@echo off
setlocal
set "SRC=%~dp0..\web\receive"
set "DST=%~dp0..\apps\android\app\src\main\assets\receive"
if not exist "%DST%" mkdir "%DST%"
copy /Y "%SRC%\index.html" "%DST%\" >nul
copy /Y "%SRC%\style.css" "%DST%\" >nul
copy /Y "%SRC%\app.js" "%DST%\" >nul
echo Synced web/receive to Android assets
