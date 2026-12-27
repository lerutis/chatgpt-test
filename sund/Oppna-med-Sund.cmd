@echo off
"%~dp0Sund.exe" --register-open
if errorlevel 1 exit /b 1
echo Sund har lagts till som val under "Oppna med" for .torrent.
echo Ditt standardprogram har inte andrats.
pause
