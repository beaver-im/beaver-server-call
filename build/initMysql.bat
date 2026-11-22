@echo off
REM 初始化 beaver_call 库表
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Call DB Init" cmd /k "cd /d !ROOT_DIR! && go run main.go -db"
