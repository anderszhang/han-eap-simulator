#!/bin/bash

set -e

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_FRONTEND_DIR="$ROOT_DIR/../han-eap-simulator-community"
if [ ! -d "$DEFAULT_FRONTEND_DIR" ] && [ -d "$ROOT_DIR/../hh-eap-simulator-community" ]; then
    DEFAULT_FRONTEND_DIR="$ROOT_DIR/../hh-eap-simulator-community"
fi
FRONTEND_DIR=${FRONTEND_DIR:-"$DEFAULT_FRONTEND_DIR"}
CHECKLIST_TEMPLATE_URL=${CHECKLIST_TEMPLATE_URL:-"/checklist_template.xlsm"}
OUTPUT_DIR=${OUTPUT_DIR:-"$ROOT_DIR/out"}
APP_NAME=${APP_NAME:-"han_eap_simulator"}
VERSION_RAW=${VERSION:-$(cat "$ROOT_DIR/VERSION" 2>/dev/null || echo "0.0.0")}
VERSION_SLUG=$(printf '%s' "$VERSION_RAW" | tr '[:upper:]' '[:lower:]' | sed -E 's/^[[:space:]]+|[[:space:]]+$//g; s/[^a-z0-9._-]+/-/g; s/^-+|-+$//g')
VERSION_LABEL="v${VERSION_SLUG#v}"
TARGETS=${TARGETS:-"linux/amd64 windows/amd64 macos/amd64"}
SEED_PROFILE=${SEED_PROFILE:-commercial}
case "$SEED_PROFILE" in
    community|commercial) ;;
    private|internal) SEED_PROFILE=commercial ;;
    *)
        echo "❌ 不支持的数据版本: $SEED_PROFILE"
        echo "支持: community, commercial"
        exit 1
        ;;
esac
cd "$ROOT_DIR"

echo "=== Han Eap Simulator 内部完整构建脚本 ==="
echo "注意: commercial 数据版本会复制私有 migrations；公开发行请使用 ./build-public-release.sh"
echo "前端源码: $FRONTEND_DIR"
echo "输出目录: $OUTPUT_DIR"
echo "版本号: $VERSION_LABEL"
echo "目标系统: $TARGETS"
echo "数据版本: $SEED_PROFILE"
echo

GO_CMD=${GO_CMD:-go}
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

if ! command -v npm >/dev/null 2>&1; then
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

echo "🗑️  清空输出目录..."
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

echo "📦 构建前端..."
(cd "$FRONTEND_DIR" && npm ci && VITE_CHECKLIST_TEMPLATE_URL="$CHECKLIST_TEMPLATE_URL" npm run build)

if [ ! -d "$FRONTEND_DIR/dist" ]; then
    echo "❌ 前端构建失败"
    exit 1
fi
echo "✅ 前端构建成功"
echo

write_config_files() {
    local target_dir="$1"

    cp config.example.env "$target_dir/config.example.env"
    cat > "$target_dir/config.env" <<EOF
PORT=8080
DB_PATH=./database/eap.db
SEED_PROFILE=$SEED_PROFILE
JWT_SECRET=han-eap-simulator-local-signing-secret-please-change
FRONTEND_DIST_DIR=./frontend/dist
LOG_DIR=./logs
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
EOF
}

write_unix_scripts() {
    local target_dir="$1"
    local binary_name="$2"

    cat > "$target_dir/start.sh" <<SCRIPT
#!/bin/bash
set -e

DIR="\$(cd "\$(dirname "\$0")" && pwd)"
CONFIG_FILE="\${CONFIG_FILE:-\$DIR/config.env}"
if [ -f "\$CONFIG_FILE" ]; then
    PORT=\$(grep -E '^PORT=' "\$CONFIG_FILE" | tail -1 | cut -d= -f2- | tr -d '"' | sed 's/^://')
fi
PORT=\${PORT:-8080}

PID_FILE="\$DIR/han_eap_simulator.pid"

if [ -f "\$PID_FILE" ]; then
    PID=\$(cat "\$PID_FILE")
    if ps -p "\$PID" > /dev/null 2>&1; then
        echo "Han Eap Simulator is already running (PID: \$PID)"
        echo "Access: http://localhost:\$PORT"
        exit 1
    fi
fi

echo "Starting Han Eap Simulator on port \$PORT..."
cd "\$DIR"
CONFIG_FILE="\$CONFIG_FILE" nohup ./$binary_name > han_eap_simulator.log 2>&1 &
echo \$! > han_eap_simulator.pid
echo "Started with PID: \$!"
echo "Access: http://localhost:\$PORT"
echo "Logs: han_eap_simulator.log"
SCRIPT
    chmod +x "$target_dir/start.sh"

    cat > "$target_dir/stop.sh" <<'SCRIPT'
#!/bin/bash
set -e

PID_FILE="$(dirname "$0")/han_eap_simulator.pid"

if [ ! -f "$PID_FILE" ]; then
    echo "Han Eap Simulator is not running (PID file not found)"
    exit 1
fi

PID=$(cat "$PID_FILE")
if ! ps -p "$PID" > /dev/null 2>&1; then
    echo "Han Eap Simulator is not running"
    rm -f "$PID_FILE"
    exit 1
fi

echo "Stopping Han Eap Simulator (PID: $PID)..."
kill "$PID"
rm -f "$PID_FILE"
echo "Stopped."
SCRIPT
    chmod +x "$target_dir/stop.sh"

    cat > "$target_dir/restart.sh" <<'SCRIPT'
#!/bin/bash
set -e

DIR="$(dirname "$0")"
echo "Restarting Han Eap Simulator..."
"$DIR/stop.sh" || true
sleep 1
"$DIR/start.sh"
SCRIPT
    chmod +x "$target_dir/restart.sh"
}

write_windows_scripts() {
    local target_dir="$1"
    local binary_name="$2"

    cat > "$target_dir/start.bat" <<BATCH
@echo off
setlocal enabledelayedexpansion

cd /d "%~dp0"

set "PORT=8080"
if not defined CONFIG_FILE set "CONFIG_FILE=%~dp0config.env"
if exist "!CONFIG_FILE!" (
  for /f "tokens=1,* delims==" %%a in ('type "!CONFIG_FILE!" ^| findstr /B "PORT="') do (
    set "RAW=%%b"
    set "RAW=!RAW::=!"
    set "RAW=!RAW:"=!"
    set "PORT=!RAW!"
  )
)

if exist "han_eap_simulator.pid" (
    set /p PID=<han_eap_simulator.pid
    tasklist /FI "PID eq !PID!" 2>nul | findstr "!PID!" >nul
    if !errorlevel! equ 0 (
        echo Han Eap Simulator is already running (PID: !PID!)
        echo Access: http://localhost:!PORT!
        exit /b 1
    )
)

echo Starting Han Eap Simulator on port !PORT!...
start /B $binary_name > han_eap_simulator.log 2>&1
for /f "tokens=2" %%a in ('tasklist /FI "IMAGENAME eq $binary_name" /FO LIST ^| findstr /C:"PID:"') do (
    echo %%a > han_eap_simulator.pid
)
echo Started.
echo Access: http://localhost:!PORT!
echo Logs: han_eap_simulator.log
BATCH

    cat > "$target_dir/stop.bat" <<'BATCH'
@echo off
cd /d "%~dp0"

if not exist "han_eap_simulator.pid" (
    echo Han Eap Simulator is not running
    exit /b 1
)

set /p PID=<han_eap_simulator.pid
echo Stopping Han Eap Simulator (PID: %PID%)...
taskkill /PID %PID% /F >nul 2>&1
del han_eap_simulator.pid
echo Stopped.
BATCH

    cat > "$target_dir/restart.bat" <<'BATCH'
@echo off
cd /d "%~dp0"
echo Restarting Han Eap Simulator...
call stop.bat
ping -n 2 127.0.0.1 >nul
call start.bat
BATCH
}

package_common_files() {
    local target_dir="$1"

    mkdir -p "$target_dir/frontend" "$target_dir/database" "$target_dir/logs"
    cp -r "$FRONTEND_DIR/dist" "$target_dir/frontend/"
    if [ -f "resource/checklist_template.xlsm" ]; then
        cp resource/checklist_template.xlsm "$target_dir/frontend/dist/checklist_template.xlsm"
    fi
    if [ "$SEED_PROFILE" = "community" ]; then
        cp -r backend/migrations-community "$target_dir/migrations"
    else
        cp -r backend/migrations "$target_dir/" 2>/dev/null || true
        if [ -f "resource/eqplist.xlsx" ]; then
            mkdir -p "$target_dir/resource"
            cp resource/eqplist.xlsx "$target_dir/resource/eqplist.xlsx"
        fi
    fi
    cp VERSION "$target_dir/" 2>/dev/null || true
    write_config_files "$target_dir"
}

target_dir_for() {
    local os="$1"
    local arch="$2"
    echo "$OUTPUT_DIR/${APP_NAME}-${os}-${VERSION_LABEL}-${arch}"
}

cc_for_target() {
    local os="$1"
    local arch="$2"

    case "$os/$arch" in
        linux/amd64)
            echo "${LINUX_AMD64_CC:-gcc}"
            ;;
        linux/arm64)
            echo "${LINUX_ARM64_CC:-aarch64-linux-gnu-gcc}"
            ;;
        windows/amd64)
            echo "${WINDOWS_AMD64_CC:-x86_64-w64-mingw32-gcc}"
            ;;
        windows/arm64)
            echo "${WINDOWS_ARM64_CC:-aarch64-w64-mingw32-gcc}"
            ;;
        macos/amd64|darwin/amd64)
            if [ -n "${MACOS_AMD64_CC:-}" ]; then
                echo "$MACOS_AMD64_CC"
            elif [ -n "${MACOS_CC:-}" ]; then
                echo "$MACOS_CC"
            else
                echo "o64-clang"
            fi
            ;;
        macos/arm64|darwin/arm64)
            if [ -n "${MACOS_ARM64_CC:-}" ]; then
                echo "$MACOS_ARM64_CC"
            elif [ -n "${MACOS_CC:-}" ]; then
                echo "$MACOS_CC"
            else
                echo "oa64-clang"
            fi
            ;;
        *)
            return 1
            ;;
    esac
}

normalize_os() {
    case "$1" in
        mac|macos|darwin) echo "macos" ;;
        linux) echo "linux" ;;
        windows|win) echo "windows" ;;
        *) return 1 ;;
    esac
}

normalize_arch() {
    case "$1" in
        amd64|x64|64|x86_64) echo "amd64" ;;
        arm64|aarch64) echo "arm64" ;;
        *) return 1 ;;
    esac
}

goos_for() {
    case "$1" in
        macos) echo "darwin" ;;
        *) echo "$1" ;;
    esac
}

print_macos_dependency_help() {
    local arch="$1"
    local cc="$2"

    echo "macOS/$arch 需要 CGO darwin 编译器: $cc"
    echo "macOS 本机:"
    echo "  xcode-select --install"
    echo "Linux 交叉编译:"
    echo "  sudo apt-get install -y clang cmake make patch libssl-dev lzma-dev libxml2-dev xar"
    echo "  git clone https://github.com/tpoechtrager/osxcross.git"
    echo "  # 将合法取得的 MacOSX*.sdk.tar.xz 放到 osxcross/tarballs/"
    echo "  cd osxcross && UNATTENDED=1 ./build.sh"
    echo "  export PATH=\"\$PWD/target/bin:\$PATH\""
    echo "  MACOS_AMD64_CC=o64-clang MACOS_ARM64_CC=oa64-clang TARGETS=\"macos/$arch\" ./build.sh"
}

build_linux() {
    local arch="$1"
    local target_dir
    local cc

    target_dir=$(target_dir_for "linux" "$arch")
    cc=$(cc_for_target "linux" "$arch")

    echo "🔧 构建 Linux/$arch 发行包..."
    if [ "$arch" != "amd64" ] && ! command -v "$cc" >/dev/null 2>&1; then
        echo "❌ Linux/$arch 构建失败: 缺少 $cc"
        echo "本项目使用 CGO SQLite/SQLCipher 驱动，交叉编译需要对应架构的 C 编译器。"
        exit 1
    fi
    mkdir -p "$target_dir"
    (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=linux GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    package_common_files "$target_dir"
    write_unix_scripts "$target_dir" "$APP_NAME"
    echo "✅ Linux 发行包: $target_dir"
    echo
}

build_windows() {
    local arch="$1"
    local target_dir
    local cc

    target_dir=$(target_dir_for "windows" "$arch")
    cc=$(cc_for_target "windows" "$arch")

    echo "🔧 构建 Windows/$arch 发行包..."
    if ! command -v "$cc" >/dev/null 2>&1; then
        echo "❌ Windows/$arch 构建失败: 缺少 $cc"
        echo "本项目使用 CGO SQLite/SQLCipher 驱动，Windows 版不能用 CGO_ENABLED=0 交叉编译。"
        echo "请先安装对应架构的 mingw-w64 后重新运行 ./build.sh。"
        exit 1
    fi
    mkdir -p "$target_dir"
    (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=windows GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME.exe" .)
    package_common_files "$target_dir"
    write_windows_scripts "$target_dir" "$APP_NAME.exe"
    echo "✅ Windows 发行包: $target_dir"
    echo
}

build_macos() {
    local arch="$1"
    local target_dir
    local host_goos
    local cc

    target_dir=$(target_dir_for "macos" "$arch")
    cc=$(cc_for_target "macos" "$arch")

    echo "🔧 构建 macOS/$arch 发行包..."
    host_goos=$("$GO_CMD" env GOOS)
    if [ "$host_goos" = "darwin" ]; then
        if ! xcrun --find clang >/dev/null 2>&1; then
            echo "❌ macOS/$arch 构建失败: 缺少 Xcode Command Line Tools"
            print_macos_dependency_help "$arch" "clang"
            exit 1
        fi
        mkdir -p "$target_dir"
        (cd backend && CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    else
        if ! command -v "$cc" >/dev/null 2>&1; then
            if [ "${REQUIRE_ALL_TARGETS:-0}" != "1" ]; then
                echo "⚠️  跳过 macOS/$arch: 当前系统不是 macOS，且未找到 $cc"
                echo "如需强制所有目标必须成功，设置 REQUIRE_ALL_TARGETS=1。"
                print_macos_dependency_help "$arch" "$cc"
                echo
                return 0
            fi
            echo "❌ macOS/$arch 构建失败: 当前系统不是 macOS，且未找到 $cc"
            echo "本项目使用 CGO SQLite/SQLCipher 驱动，macOS 版不能用 CGO_ENABLED=0 交叉编译。"
            print_macos_dependency_help "$arch" "$cc"
            exit 1
        fi
        mkdir -p "$target_dir"
        (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=darwin GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    fi
    package_common_files "$target_dir"
    write_unix_scripts "$target_dir" "$APP_NAME"
    echo "✅ macOS 发行包: $target_dir"
    echo
}

for target in $TARGETS; do
    target_os=${target%%/*}
    if [ "$target" = "$target_os" ]; then
        target_arch="amd64"
    else
        target_arch=${target#*/}
    fi
    if ! target_os=$(normalize_os "$target_os"); then
        echo "❌ 不支持的目标系统: ${target%%/*}"
        echo "支持: linux windows macos"
        exit 1
    fi
    if ! target_arch=$(normalize_arch "$target_arch"); then
        echo "❌ 不支持的目标架构: ${target#*/}"
        echo "支持: amd64 arm64"
        exit 1
    fi

    case "$target_os" in
        linux)
            build_linux "$target_arch"
            ;;
        windows)
            build_windows "$target_arch"
            ;;
        macos)
            build_macos "$target_arch"
            ;;
        *)
            echo "❌ 不支持的目标系统: $target_os"
            echo "支持: linux windows macos"
            exit 1
            ;;
    esac
done

echo "🎉 构建完成！编译产物已按系统保存到 $OUTPUT_DIR/"
echo ""
echo "使用方式:"
echo "  Linux:   cd $OUTPUT_DIR/${APP_NAME}-linux-${VERSION_LABEL}-amd64 && ./start.sh"
echo "  Windows: 打开 $OUTPUT_DIR/${APP_NAME}-windows-${VERSION_LABEL}-amd64/${APP_NAME}.exe"
if compgen -G "$OUTPUT_DIR/${APP_NAME}-macos-${VERSION_LABEL}-*" > /dev/null; then
    echo "  macOS:   cd $OUTPUT_DIR/${APP_NAME}-macos-${VERSION_LABEL}-amd64 && ./start.sh"
else
    echo "  macOS:   本次未生成（缺少 macOS CGO 交叉编译器时会跳过）"
fi
echo ""
echo "端口和 JWT 配置: 修改对应系统目录下的 config.env"
echo "管理员密码: 首次打开新数据库时在 Web 设置页创建"
