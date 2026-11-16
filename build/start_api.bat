@echo off
REM 启动 open API 服务（开放平台网关）
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Open API" cmd /k "cd /d !ROOT_DIR!\app\open\open_api && go run open.go"
