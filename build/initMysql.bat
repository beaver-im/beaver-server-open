@echo off
REM 初始化 beaver_open 库表（开放平台）
setlocal enabledelayedexpansion

for %%i in ("%~dp0..") do set "ROOT_DIR=%%~fi"

wt new-tab --title "Open DB Init" cmd /k "cd /d !ROOT_DIR! && go run main.go -db"
