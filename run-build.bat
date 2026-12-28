@echo off
title CEX Build Preview

REM This file is intentionally ASCII-only. The console codepage on a zh-CN Windows
REM is GBK, so non-ASCII text here can come out as mojibake or even break parsing.

REM Serves the production build from cex-vue\dist, the same way run-build.bat in
REM claycms-nft serves nft-react\build. It does NOT build anything: run
REM "npm run build" in cex-vue first, or this serves whatever was built last.

if not exist "%~dp0cex-vue\dist\index.html" (
  echo [ERROR] cex-vue\dist\index.html not found.
  echo         Run "npm run build" in cex-vue first.
  echo.
  pause
  exit /b 1
)

REM Warn if a previous preview is still holding the port. Without this the window
REM opens and immediately dies with a bind error that is easy to miss.
netstat -ano | findstr ":5173" | findstr "LISTENING" >nul 2>&1
if not errorlevel 1 (
  echo [WARN] Port 5173 is already in use - a previous preview is probably still running.
  echo        Close that window first, or the new server will fail to start.
  echo.
)

echo ============================================
echo   Serving cex-vue\dist ...
echo ============================================
echo.
echo   preview   http://127.0.0.1:5173
echo.
echo Note: the build calls the API base baked in at build time
echo       (VITE_API_BASE, see cex-vue\.env.production), so data may
echo       not load here. Static pages still render.
echo.
echo Press Ctrl+C to stop.
echo.

cd /d "%~dp0cex-vue"
python -m http.server 5173 -d dist --bind 127.0.0.1
