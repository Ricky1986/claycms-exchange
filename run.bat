@echo off
title CEX Launcher

REM This file is intentionally ASCII-only (see run-build.bat): the console
REM codepage on a zh-CN Windows is GBK, so non-ASCII text can come out as
REM mojibake or break parsing.

echo ============================================
echo   Starting backend cex-go ...
echo ============================================
start "CEX Backend" cmd /k "cd /d %~dp0cex-go && go mod tidy && go run ."

echo ============================================
echo   Starting frontend cex-nuxt ...
echo ============================================
REM Nuxt needs its generated .nuxt directory; install deps on first run.
REM Only one dev server may run per project directory - Nuxt keeps a lock in
REM .nuxt\dev-server.json, so a second window will fail even on another port.
if not exist "%~dp0cex-nuxt\node_modules" (
  start "CEX Frontend" cmd /k "cd /d %~dp0cex-nuxt && npm install && npm run dev"
) else (
  start "CEX Frontend" cmd /k "cd /d %~dp0cex-nuxt && npm run dev"
)

echo.
echo Frontend: http://localhost:3000   (cex-nuxt, npm run dev)
echo Backend:  http://localhost:8080   (cex-go)
echo.
echo Backend and frontend started in separate windows.
echo Close each window to stop the corresponding service.
pause
