#!/bin/bash

echo "=== EAP Simulator 构建和启动脚本 ==="
echo

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: Go 未安装"
    exit 1
fi

# 检查npm是否安装
if ! command -v npm &> /dev/null; then
    echo "❌ 错误: npm 未安装"
    exit 1
fi

echo "✅ 环境检查通过"
echo

# 清空输出目录
echo "🗑️  清空输出目录..."
rm -rf out/
mkdir -p out/frontend

# 构建前端
echo "📦 构建前端..."
cd frontend
npm install
npm run build
cd ..

if [ ! -d "frontend/dist" ]; then
    echo "❌ 前端构建失败"
    exit 1
fi

# 复制前端构建产物到 out 目录
echo "📋 复制前端文件到 out/frontend..."
cp -r frontend/dist out/frontend/
echo "✅ 前端构建成功"
echo

# 构建后端 (Linux)
echo "🔧 构建后端 (Linux)..."
cd backend
go build -o ../out/eap-simulator .
cd ..

if [ ! -f "out/eap-simulator" ]; then
    echo "❌ Linux 后端构建失败"
    exit 1
fi

echo "✅ Linux 后端构建成功"

# 构建后端 (Windows)
echo "🔧 构建后端 (Windows)..."
cd backend
GOOS=windows GOARCH=amd64 go build -o ../out/eap-simulator.exe .
cd ..

if [ ! -f "out/eap-simulator.exe" ]; then
    echo "❌ Windows 后端构建失败"
    exit 1
fi

echo "✅ Windows 后端构建成功"
echo

# 复制数据库目录到构建输出
echo "📋 复制数据库目录..."
mkdir -p out/database 2>/dev/null || true
cp -r backend/database out/ 2>/dev/null || true
echo "✅ 数据库目录复制成功"
echo

# 复制 migrations 目录到构建输出
echo "📋 复制 migrations 目录..."
cp -r backend/migrations out/ 2>/dev/null || true
echo "✅ migrations 目录复制成功"
echo

# 复制 VERSION 文件
echo "📋 复制 VERSION 文件..."
cp VERSION out/ 2>/dev/null || true
echo "✅ VERSION 文件复制成功"
echo

# 生成配置文件
echo "⚙️  生成配置文件..."
cat > out/config.json << 'EOF'
{
  "port": 8080
}
EOF
echo "✅ 配置文件已生成"
echo

# 生成 Linux 启动脚本
echo "📝 生成 Linux 启动脚本..."

cat > out/start.sh << 'SCRIPT'
#!/bin/bash
set -e

CONFIG_FILE="$(dirname "$0")/config.json"
if [ -f "$CONFIG_FILE" ]; then
    PORT=$(grep -o '"port"[[:space:]]*:[[:space:]]*[0-9]*' "$CONFIG_FILE" | grep -o '[0-9]*' | head -1)
fi
PORT=${PORT:-8080}

PID_FILE="$(dirname "$0")/eap-simulator.pid"

if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if ps -p "$PID" > /dev/null 2>&1; then
        echo "EAP Simulator is already running (PID: $PID)"
        echo "Access: http://localhost:$PORT"
        exit 1
    fi
fi

echo "Starting EAP Simulator on port $PORT..."
cd "$(dirname "$0")"
PORT=":$PORT" nohup ./eap-simulator > eap-simulator.log 2>&1 &
echo $! > eap-simulator.pid
echo "Started with PID: $!"
echo "Access: http://localhost:$PORT"
echo "Logs: eap-simulator.log"
SCRIPT
chmod +x out/start.sh

cat > out/stop.sh << 'SCRIPT'
#!/bin/bash
set -e

PID_FILE="$(dirname "$0")/eap-simulator.pid"

if [ ! -f "$PID_FILE" ]; then
    echo "EAP Simulator is not running (PID file not found)"
    exit 1
fi

PID=$(cat "$PID_FILE")
if ! ps -p "$PID" > /dev/null 2>&1; then
    echo "EAP Simulator is not running"
    rm -f "$PID_FILE"
    exit 1
fi

echo "Stopping EAP Simulator (PID: $PID)..."
kill "$PID"
rm -f "$PID_FILE"
echo "Stopped."
SCRIPT
chmod +x out/stop.sh

cat > out/restart.sh << 'SCRIPT'
#!/bin/bash
set -e

DIR="$(dirname "$0")"
echo "Restarting EAP Simulator..."
"$DIR/stop.sh" || true
sleep 1
"$DIR/start.sh"
SCRIPT
chmod +x out/restart.sh

echo "✅ Linux 脚本已生成"
echo

# 生成 Windows 启动脚本
echo "📝 生成 Windows 启动脚本..."

cat > out/start.bat << 'BATCH'
@echo off
setlocal enabledelayedexpansion

cd /d "%~dp0"

set "PORT=8080"
for /f "tokens=2 delims=:," %%a in ('type config.json ^| findstr /C:""port""') do (
    set "RAW=%%a"
    set "RAW=!RAW: =!"
    set "RAW=!RAW:"=!"
    set "PORT=!RAW!"
)

if exist "eap-simulator.pid" (
    set /p PID=<eap-simulator.pid
    tasklist /FI "PID eq !PID!" 2>nul | findstr "!PID!" >nul
    if !errorlevel! equ 0 (
        echo EAP Simulator is already running (PID: !PID!)
        echo Access: http://localhost:!PORT!
        exit /b 1
    )
)

echo Starting EAP Simulator on port !PORT!...
set "PORT=:!PORT!"
start /B eap-simulator.exe > eap-simulator.log 2>&1
for /f "tokens=2" %%a in ('tasklist /FI "IMAGENAME eq eap-simulator.exe" /FO LIST ^| findstr /C:"PID:"') do (
    echo %%a > eap-simulator.pid
)
echo Started.
echo Access: http://localhost:!PORT!
echo Logs: eap-simulator.log
BATCH

cat > out/stop.bat << 'BATCH'
@echo off
cd /d "%~dp0"

if not exist "eap-simulator.pid" (
    echo EAP Simulator is not running
    exit /b 1
)

set /p PID=<eap-simulator.pid
echo Stopping EAP Simulator (PID: %PID%)...
taskkill /PID %PID% /F >nul 2>&1
del eap-simulator.pid
echo Stopped.
BATCH

cat > out/restart.bat << 'BATCH'
@echo off
cd /d "%~dp0"
echo Restarting EAP Simulator...
call stop.bat
ping -n 2 127.0.0.1 >nul
call start.bat
BATCH

echo "✅ Windows 脚本已生成"
echo

echo "🎉 构建完成！编译产物已保存到 out/ 目录"
echo ""
echo "使用方式:"
echo "  Linux:   cd out && ./start.sh"
echo "  Windows: cd out && start.bat"
echo ""
echo "端口配置: 修改 out/config.json 中的 port 字段"
