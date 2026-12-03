@echo off
REM 启动 call API 服务
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Call API" cmd /k "cd /d !ROOT_DIR!\app\call\call_api && go run call.go"
