@echo off
cd /d "%~dp0"
where node >nul 2>nul || (echo Installera Node.js 24 LTS och starta igen. & pause & exit /b 1)
node server.mjs
pause
