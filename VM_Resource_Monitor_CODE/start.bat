@echo off
cd /d "%~dp0"
start "VM Monitor Server" cmd /k "go run ."
timeout /t 3 >nul
start http://localhost:8080
