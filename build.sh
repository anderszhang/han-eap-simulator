#!/bin/bash

set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR=${FRONTEND_DIR:-"$ROOT_DIR/../hh-eap-simulator-community"}
CHECKLIST_TEMPLATE_URL=${CHECKLIST_TEMPLATE_URL:-"/checklist_template.xlsm"}
cd "$ROOT_DIR"

echo "=== HH EAP Simulator 内部完整构建脚本 ==="
echo "注意: 本脚本会复制私有 migrations，仅用于内部构建；公开发行请使用 ./build-public-release.sh"
echo "前端源码: $FRONTEND_DIR"
echo

# 检查Go是否安装
GO_CMD="go"
if ! GO_VERSION_OUTPUT=$($GO_CMD version 2>&1); then
    if [ -x "/snap/go/current/bin/go" ] && GO_VERSION_OUTPUT=$(/snap/go/current/bin/go version 2>&1); then
        GO_CMD="/snap/go/current/bin/go"
    else
        echo "❌ 错误: Go 不可用"
        echo "$GO_VERSION_OUTPUT"
        exit 1
    fi
fi

if [ -z "$GO_VERSION_OUTPUT" ]; then
    echo "❌ 错误: Go 未安装"
    exit 1
fi

# 检查npm是否安装
if ! command -v npm &> /dev/null; then
    echo "❌ 错误: npm 未安装"
    exit 1
fi
if [ ! -f "$FRONTEND_DIR/package.json" ]; then
    echo "❌ 错误: 未找到前端仓库: $FRONTEND_DIR"
    echo "可通过 FRONTEND_DIR 指定前端工作副本路径"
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
(cd "$FRONTEND_DIR" && npm ci && VITE_CHECKLIST_TEMPLATE_URL="$CHECKLIST_TEMPLATE_URL" npm run build)

if [ ! -d "$FRONTEND_DIR/dist" ]; then
    echo "❌ 前端构建失败"
    exit 1
fi

# 复制前端构建产物到 out 目录
echo "📋 复制前端文件到 out/frontend..."
cp -r "$FRONTEND_DIR/dist" out/frontend/
if [ -f "resource/checklist_template.xlsm" ]; then
    cp resource/checklist_template.xlsm out/frontend/dist/checklist_template.xlsm
fi
echo "✅ 前端构建成功"
echo

# 构建后端 (Linux)
echo "🔧 构建后端 (Linux)..."
cd backend
"$GO_CMD" build -o ../out/hh_eap_simualator .
cd ..

if [ ! -f "out/hh_eap_simualator" ]; then
    echo "❌ Linux 后端构建失败"
    exit 1
fi

echo "✅ Linux 后端构建成功"

# 构建后端 (Windows)
echo "🔧 构建后端 (Windows)..."
if ! command -v x86_64-w64-mingw32-gcc &> /dev/null; then
    echo "❌ Windows 后端构建失败: 缺少 x86_64-w64-mingw32-gcc"
    echo "本项目使用 CGO SQLite/SQLCipher 驱动，Windows 版不能用 CGO_ENABLED=0 交叉编译。"
    echo "请先安装 mingw-w64 后重新运行 ./build.sh。"
    exit 1
fi
cd backend
CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 "$GO_CMD" build -o ../out/hh_eap_simualator.exe .
cd ..

if [ ! -f "out/hh_eap_simualator.exe" ]; then
    echo "❌ Windows 后端构建失败"
    exit 1
fi

echo "✅ Windows 后端构建成功"
echo

# 创建运行数据库目录；发布产物不得包含开发机的数据库文件
echo "📋 创建空数据库目录..."
mkdir -p out/database
echo "✅ 空数据库目录创建成功"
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
DB_KEY=${DB_KEY:-""}
JWT_SECRET=${JWT_SECRET:-"hh-eap-simulator-local-signing-secret-please-change"}
INITIAL_ADMIN_PASSWORD=${INITIAL_ADMIN_PASSWORD:-"hh-eap-local-admin"}

if [ -z "$JWT_SECRET" ]; then
    echo "JWT_SECRET is required and must contain at least 32 characters."
    echo "For a new database, also set INITIAL_ADMIN_PASSWORD (at least 12 characters)."
    exit 1
fi

PID_FILE="$(dirname "$0")/hh_eap_simualator.pid"

if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if ps -p "$PID" > /dev/null 2>&1; then
        echo "HH EAP Simulator is already running (PID: $PID)"
        echo "Access: http://localhost:$PORT"
        exit 1
    fi
fi

echo "Starting HH EAP Simulator on port $PORT..."
cd "$(dirname "$0")"
PORT=":$PORT" DB_KEY="$DB_KEY" JWT_SECRET="$JWT_SECRET" INITIAL_ADMIN_PASSWORD="$INITIAL_ADMIN_PASSWORD" nohup ./hh_eap_simualator > hh_eap_simualator.log 2>&1 &
echo $! > hh_eap_simualator.pid
echo "Started with PID: $!"
echo "Access: http://localhost:$PORT"
echo "Logs: hh_eap_simualator.log"
SCRIPT
chmod +x out/start.sh

cat > out/stop.sh << 'SCRIPT'
#!/bin/bash
set -e

PID_FILE="$(dirname "$0")/hh_eap_simualator.pid"

if [ ! -f "$PID_FILE" ]; then
    echo "HH EAP Simulator is not running (PID file not found)"
    exit 1
fi

PID=$(cat "$PID_FILE")
if ! ps -p "$PID" > /dev/null 2>&1; then
    echo "HH EAP Simulator is not running"
    rm -f "$PID_FILE"
    exit 1
fi

echo "Stopping HH EAP Simulator (PID: $PID)..."
kill "$PID"
rm -f "$PID_FILE"
echo "Stopped."
SCRIPT
chmod +x out/stop.sh

cat > out/restart.sh << 'SCRIPT'
#!/bin/bash
set -e

DIR="$(dirname "$0")"
echo "Restarting HH EAP Simulator..."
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
if not defined DB_KEY set "DB_KEY="
if not defined JWT_SECRET set "JWT_SECRET=hh-eap-simulator-local-signing-secret-please-change"
if not defined INITIAL_ADMIN_PASSWORD set "INITIAL_ADMIN_PASSWORD=hh-eap-local-admin"
for /f "tokens=2 delims=:," %%a in ('type config.json ^| findstr /C:""port""') do (
    set "RAW=%%a"
    set "RAW=!RAW: =!"
    set "RAW=!RAW:"=!"
    set "PORT=!RAW!"
)

if exist "hh_eap_simualator.pid" (
    set /p PID=<hh_eap_simualator.pid
    tasklist /FI "PID eq !PID!" 2>nul | findstr "!PID!" >nul
    if !errorlevel! equ 0 (
        echo HH EAP Simulator is already running (PID: !PID!)
        echo Access: http://localhost:!PORT!
        exit /b 1
    )
)

echo Starting HH EAP Simulator on port !PORT!...
set "PORT=:!PORT!"
start /B hh_eap_simualator.exe > hh_eap_simualator.log 2>&1
for /f "tokens=2" %%a in ('tasklist /FI "IMAGENAME eq hh_eap_simualator.exe" /FO LIST ^| findstr /C:"PID:"') do (
    echo %%a > hh_eap_simualator.pid
)
echo Started.
echo Access: http://localhost:!PORT!
echo Logs: hh_eap_simualator.log
BATCH

cat > out/stop.bat << 'BATCH'
@echo off
cd /d "%~dp0"

if not exist "hh_eap_simualator.pid" (
    echo HH EAP Simulator is not running
    exit /b 1
)

set /p PID=<hh_eap_simualator.pid
echo Stopping HH EAP Simulator (PID: %PID%)...
taskkill /PID %PID% /F >nul 2>&1
del hh_eap_simualator.pid
echo Stopped.
BATCH

cat > out/restart.bat << 'BATCH'
@echo off
cd /d "%~dp0"
echo Restarting HH EAP Simulator...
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
