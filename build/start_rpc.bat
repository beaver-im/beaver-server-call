@echo off
REM 启动 call RPC 服务
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Call RPC" cmd /k "cd /d !ROOT_DIR!\app\call_rpc && go run callrpc.go"
