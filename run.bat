@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0prj"

echo ==========================================================
echo   快速启动 ServerManager2（Wails Dev 实时热重载模式）
echo   无需 build.bat 打包，修改前端后自动刷新，关闭窗口退出
echo ==========================================================
echo.

where wails >nul 2>&1
if errorlevel 1 (
    echo [错误] 未找到 wails 命令，请先安装：go install github.com/wailsapp/wails/v2/cmd/wails@latest
    pause
    exit /b 1
)
where go >nul 2>&1
if errorlevel 1 (
    echo [错误] 未找到 go 命令，请先安装 Go
    pause
    exit /b 1
)

taskkill /im ServerManager2.exe /f >nul 2>&1
taskkill /im ServerManager2-dev.exe /f >nul 2>&1

echo 正在启动 Wails 开发窗口 ...
wails dev
if errorlevel 1 (
    echo.
    echo [错误] 启动失败，请查看上方日志。
    pause
    exit /b 1
)
echo.
pause
