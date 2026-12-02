@echo off
REM Build debug APK (uses .tools\jdk-21 and local.properties sdk.dir)
setlocal
cd /d "%~dp0..\apps\android"
if not exist "..\..\artifacts\ComPhone.exe" (
  powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build-windows.ps1"
  if errorlevel 1 exit /b 1
)
if not exist "app\src\main\assets\install" mkdir "app\src\main\assets\install"
copy /Y "..\..\artifacts\ComPhone.exe" "app\src\main\assets\install\ComPhone.exe"
if errorlevel 1 exit /b 1
call "%~dp0sync-receive-assets.bat"
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0fetch-cloudflared-android.ps1"
if errorlevel 1 exit /b 1
if not exist signing mkdir signing
if not exist signing\comphone.keystore (
  set "JAVA_HOME=%~dp0..\.tools\jdk-21"
  "%JAVA_HOME%\bin\keytool.exe" -genkey -v -keystore signing\comphone.keystore -alias comphone -keyalg RSA -keysize 2048 -validity 10000 -storepass comphone -keypass comphone -dname "CN=ComPhone, OU=Dev, O=ComPhone, L=Local, ST=Local, C=TH"
)
if not exist gradlew.bat (
  echo Run once: gradle wrapper --gradle-version 8.11.1
  exit /b 1
)
set "JAVA_HOME=%~dp0..\.tools\jdk-21"
set "ANDROID_HOME=%LOCALAPPDATA%\Android\Sdk"
set "ANDROID_SDK_ROOT=%ANDROID_HOME%"
call gradlew.bat assembleRelease --no-daemon
if errorlevel 1 exit /b 1
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0sign-android-download.ps1"
if errorlevel 1 exit /b 1
copy /Y app\build\outputs\apk\release\app-release.apk ..\..\artifacts\ComPhone.apk
if not exist ..\..\bin\artifacts mkdir ..\..\bin\artifacts
copy /Y ..\..\artifacts\ComPhone.apk ..\..\bin\artifacts\ComPhone.apk
echo Built artifacts\ComPhone.apk and bin\artifacts\ComPhone.apk
