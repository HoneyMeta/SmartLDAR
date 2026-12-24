@echo off
cd /d "%~dp0"
if not exist smartldar.exe goto missing
if not exist pgsql\bin\postgres.exe goto missing
start "SmartLDAR" "%~dp0smartldar.exe" trial
exit /b
:missing
chcp 65001 >nul
echo.
echo   请先把整个压缩包解压到一个文件夹，再双击运行。
echo   Please extract the whole zip file first, then start this again.
echo.
pause
