#!/bin/bash
set -euo pipefail

PUBLIC_MIGRATIONS_DIR=${PUBLIC_MIGRATIONS_DIR:-backend/migrations-community}
SEED_PROFILE=community
OUTPUT_DIR=${PUBLIC_OUTPUT_DIR:-out-public}
APP_NAME=${APP_NAME:-han-eap-simulator}
VERSION_RAW=${VERSION:-$(cat VERSION 2>/dev/null || echo "0.0.0")}
VERSION_SLUG=$(printf '%s' "$VERSION_RAW" | tr '[:upper:]' '[:lower:]' | sed -E 's/^[[:space:]]+|[[:space:]]+$//g; s/[^a-z0-9._-]+/-/g; s/^-+|-+$//g')
VERSION_LABEL="v${VERSION_SLUG#v}"
TARGETS=${TARGETS:-"linux/amd64 windows/amd64 macos/amd64"}
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_FRONTEND_DIR="$ROOT_DIR/../han-eap-simulator-community"
if [ ! -d "$DEFAULT_FRONTEND_DIR" ] && [ -d "$ROOT_DIR/../hh-eap-simulator-community" ]; then
    DEFAULT_FRONTEND_DIR="$ROOT_DIR/../hh-eap-simulator-community"
fi
FRONTEND_DIR=${FRONTEND_DIR:-"$DEFAULT_FRONTEND_DIR"}
cd "$ROOT_DIR"

LOCAL_OSXCROSS_BIN="$ROOT_DIR/.tools/osxcross/target/bin"
if [ -d "$LOCAL_OSXCROSS_BIN" ]; then
    export PATH="$LOCAL_OSXCROSS_BIN:$PATH"
fi

if [ ! -d "$PUBLIC_MIGRATIONS_DIR" ]; then
    echo "Sanitized migration directory not found: $PUBLIC_MIGRATIONS_DIR"
    exit 1
fi
if [ ! -f "$FRONTEND_DIR/package.json" ]; then
    echo "Frontend repository not found: $FRONTEND_DIR"
    echo "Set FRONTEND_DIR to a reviewed han-eap-simulator-community checkout."
    exit 1
fi

PRIVATE_MIGRATIONS_DIR="$(readlink -f backend/migrations)"
RELEASE_MIGRATIONS_DIR="$(readlink -f "$PUBLIC_MIGRATIONS_DIR")"
if [ "$PRIVATE_MIGRATIONS_DIR" = "$RELEASE_MIGRATIONS_DIR" ]; then
    echo "Refusing to package backend/migrations in a public release."
    exit 1
fi

GO_CMD=${GO_CMD:-go}
command -v npm >/dev/null 2>&1 || { echo "npm is required."; exit 1; }
"$GO_CMD" version >/dev/null

rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

echo "Building frontend..."
(cd "$FRONTEND_DIR" && npm ci && VITE_CHECKLIST_TEMPLATE_URL="/checklist_template.xlsm" npm run build)

echo "Running backend tests..."
(cd backend && "$GO_CMD" test ./...)

target_dir_for() {
    local os="$1"
    local arch="$2"
    echo "$ROOT_DIR/$OUTPUT_DIR/${APP_NAME}-${os}-${VERSION_LABEL}-${arch}"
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

write_readme() {
    local target_dir="$1"
    local binary_name="$2"

    cat > "$target_dir/README.txt" <<EOF
Han Eap Simulator binary distribution

This package contains a prebuilt backend binary and matching frontend assets.
Before first start, configure:
  JWT_SECRET                 required, at least 32 characters
  SEED_PROFILE               fixed to community for this package
  PORT                       optional, defaults to 8080

Create config.env from config.example.env, or provide the same keys as
environment variables. Environment variables take precedence over config.env.
When a new database is created, open the web UI and set the admin password
on the first-run setup page. The database key is built into the binary and is
not stored in config.env.

Example:
  cp config.example.env config.env
  ./$binary_name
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

PID_FILE="\$DIR/${APP_NAME}.pid"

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
CONFIG_FILE="\$CONFIG_FILE" nohup ./$binary_name > ${APP_NAME}.log 2>&1 &
echo \$! > "\$PID_FILE"
echo "Started with PID: \$!"
echo "Access: http://localhost:\$PORT"
echo "Logs: ${APP_NAME}.log"
SCRIPT
    chmod +x "$target_dir/start.sh"

    cat > "$target_dir/stop.sh" <<SCRIPT
#!/bin/bash
set -e

PID_FILE="\$(dirname "\$0")/${APP_NAME}.pid"

if [ ! -f "\$PID_FILE" ]; then
    echo "Han Eap Simulator is not running (PID file not found)"
    exit 1
fi

PID=\$(cat "\$PID_FILE")
if ! ps -p "\$PID" > /dev/null 2>&1; then
    echo "Han Eap Simulator is not running"
    rm -f "\$PID_FILE"
    exit 1
fi

echo "Stopping Han Eap Simulator (PID: \$PID)..."
kill "\$PID"
rm -f "\$PID_FILE"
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

if exist "${APP_NAME}.pid" (
    set /p PID=<${APP_NAME}.pid
    tasklist /FI "PID eq !PID!" 2>nul | findstr "!PID!" >nul
    if !errorlevel! equ 0 (
        echo Han Eap Simulator is already running (PID: !PID!)
        echo Access: http://localhost:!PORT!
        exit /b 1
    )
)

echo Starting Han Eap Simulator on port !PORT!...
start /B $binary_name > ${APP_NAME}.log 2>&1
for /f "tokens=2" %%a in ('tasklist /FI "IMAGENAME eq $binary_name" /FO LIST ^| findstr /C:"PID:"') do (
    echo %%a > ${APP_NAME}.pid
)
echo Started.
echo Access: http://localhost:!PORT!
echo Logs: ${APP_NAME}.log
BATCH

    cat > "$target_dir/stop.bat" <<BATCH
@echo off
cd /d "%~dp0"

if not exist "${APP_NAME}.pid" (
    echo Han Eap Simulator is not running
    exit /b 1
)

set /p PID=<${APP_NAME}.pid
echo Stopping Han Eap Simulator (PID: %PID%)...
taskkill /PID %PID% /F >nul 2>&1
del ${APP_NAME}.pid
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
    local binary_name="$2"

    mkdir -p "$target_dir/frontend" "$target_dir/database" "$target_dir/logs"
    cp -r "$FRONTEND_DIR/dist" "$target_dir/frontend/"
    rm -f "$target_dir/frontend/dist/checklist_template.xlsm"
    cp -r "$PUBLIC_MIGRATIONS_DIR" "$target_dir/migrations"
    cp VERSION "$target_dir/" 2>/dev/null || true
    write_config_files "$target_dir"
    write_readme "$target_dir" "$binary_name"
}

print_macos_dependency_help() {
    local arch="$1"
    local cc="$2"

    echo "macOS/$arch requires a CGO darwin compiler: $cc"
    echo "On macOS, install Xcode Command Line Tools: xcode-select --install"
    echo "On Linux, install osxcross, place a legal MacOSX*.sdk.tar.* in .tools/osxcross/tarballs/, then run:"
    echo "  cd .tools/osxcross && UNATTENDED=1 ./build.sh"
    echo "The local osxcross bin directory is detected automatically when present."
}

build_linux() {
    local arch="$1"
    local target_dir
    local cc

    target_dir=$(target_dir_for "linux" "$arch")
    cc=$(cc_for_target "linux" "$arch")
    echo "Building Linux/$arch public package..."
    if [ "$arch" != "amd64" ] && ! command -v "$cc" >/dev/null 2>&1; then
        echo "Linux/$arch build failed: missing $cc"
        exit 1
    fi
    mkdir -p "$target_dir"
    (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=linux GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    package_common_files "$target_dir" "$APP_NAME"
    write_unix_scripts "$target_dir" "$APP_NAME"
    echo "Linux package: $target_dir"
}

build_windows() {
    local arch="$1"
    local target_dir
    local cc

    target_dir=$(target_dir_for "windows" "$arch")
    cc=$(cc_for_target "windows" "$arch")
    echo "Building Windows/$arch public package..."
    if ! command -v "$cc" >/dev/null 2>&1; then
        echo "Windows/$arch build failed: missing $cc"
        echo "Install mingw-w64 for the target architecture and rerun."
        exit 1
    fi
    mkdir -p "$target_dir"
    (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=windows GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME.exe" .)
    package_common_files "$target_dir" "$APP_NAME.exe"
    write_windows_scripts "$target_dir" "$APP_NAME.exe"
    echo "Windows package: $target_dir"
}

build_macos() {
    local arch="$1"
    local target_dir
    local host_goos
    local cc

    target_dir=$(target_dir_for "macos" "$arch")
    cc=$(cc_for_target "macos" "$arch")
    host_goos=$("$GO_CMD" env GOOS)
    echo "Building macOS/$arch public package..."
    if [ "$host_goos" = "darwin" ]; then
        if ! xcrun --find clang >/dev/null 2>&1; then
            echo "macOS/$arch build failed: missing Xcode Command Line Tools"
            print_macos_dependency_help "$arch" "clang"
            exit 1
        fi
        mkdir -p "$target_dir"
        (cd backend && CGO_ENABLED=1 GOOS=darwin GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    else
        if ! command -v "$cc" >/dev/null 2>&1; then
            if [ "${REQUIRE_ALL_TARGETS:-0}" != "1" ]; then
                echo "Skipping macOS/$arch: current host is not macOS and $cc was not found."
                print_macos_dependency_help "$arch" "$cc"
                return 0
            fi
            echo "macOS/$arch build failed: current host is not macOS and $cc was not found."
            print_macos_dependency_help "$arch" "$cc"
            exit 1
        fi
        mkdir -p "$target_dir"
        (cd backend && CGO_ENABLED=1 CC="$cc" GOOS=darwin GOARCH="$arch" "$GO_CMD" build -o "$target_dir/$APP_NAME" .)
    fi
    package_common_files "$target_dir" "$APP_NAME"
    write_unix_scripts "$target_dir" "$APP_NAME"
    echo "macOS package: $target_dir"
}

for target in $TARGETS; do
    target_os=${target%%/*}
    if [ "$target" = "$target_os" ]; then
        target_arch="amd64"
    else
        target_arch=${target#*/}
    fi
    if ! target_os=$(normalize_os "$target_os"); then
        echo "Unsupported target OS: ${target%%/*}"
        echo "Supported: linux windows macos"
        exit 1
    fi
    if ! target_arch=$(normalize_arch "$target_arch"); then
        echo "Unsupported target architecture: ${target#*/}"
        echo "Supported: amd64 arm64"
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
    esac
done

echo "Public release packages prepared in $OUTPUT_DIR"
