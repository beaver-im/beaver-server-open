@echo off
REM 启动 open RPC 服务（开放平台）
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Open RPC" cmd /k "cd /d !ROOT_DIR!\app\open\open_rpc && go run openRpc.go"
