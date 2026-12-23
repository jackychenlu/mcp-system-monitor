@echo off
powershell -NoProfile -ExecutionPolicy RemoteSigned -File "%~dp0check_system.ps1"
pause
