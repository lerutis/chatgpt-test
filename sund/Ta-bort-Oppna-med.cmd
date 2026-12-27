@echo off
"%~dp0Sund.exe" --remove-open
if errorlevel 1 exit /b 1
echo Sunds registrering i "Oppna med" har tagits bort.
pause
