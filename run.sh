#!/bin/bash

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_FRONTEND_DIR="$ROOT_DIR/../han-eap-simulator-community"
if [ ! -d "$DEFAULT_FRONTEND_DIR" ] && [ -d "$ROOT_DIR/../hh-eap-simulator-community" ]; then
    DEFAULT_FRONTEND_DIR="$ROOT_DIR/../hh-eap-simulator-community"
fi
CONFIG_FILE_VALUE=${CONFIG_FILE:-"$ROOT_DIR/config.env"}

if [ -f "$CONFIG_FILE_VALUE" ]; then
    while IFS='=' read -r key value; do
        case "$key" in
            ''|\#*) continue ;;
        esac
        key="${key#export }"
        value="${value%% \#*}"
        value="${value%\"}"
        value="${value#\"}"
        value="${value%\'}"
        value="${value#\'}"
        if [ -z "${!key}" ]; then
            export "$key=$value"
        fi
    done < "$CONFIG_FILE_VALUE"
fi

if [ -f "$ROOT_DIR/.env.local" ]; then
    set -a
    . "$ROOT_DIR/.env.local"
    set +a
fi

FRONTEND_DIR=${FRONTEND_DIR:-"$DEFAULT_FRONTEND_DIR"}
MODE=${1:-"prod"}
CHECKLIST_TEMPLATE_URL=${CHECKLIST_TEMPLATE_URL:-"http://localhost:8080/checklist_template.xlsm"}

GO_CMD="go"
GO_VERSION_OUTPUT=$($GO_CMD version 2>&1)
if [ $? -ne 0 ] && [ -x "/snap/go/current/bin/go" ]; then
    SNAP_GO_VERSION_OUTPUT=$(/snap/go/current/bin/go version 2>&1)
    if [ $? -eq 0 ]; then
        GO_CMD="/snap/go/current/bin/go"
        GO_VERSION_OUTPUT="$SNAP_GO_VERSION_OUTPUT"
    fi
fi

if [ "$MODE" = "migrate" ]; then
    echo "=== Han Eap Simulator 数据库迁移 ==="
    echo
    echo "📦 执行迁移..."
    echo "数据库: ${DB_PATH:-由配置文件或程序默认值决定}"
    echo
    if [ -z "$GO_VERSION_OUTPUT" ] || ! $GO_CMD version >/dev/null 2>&1; then
        echo "❌ Go 工具链不可用，无法执行迁移"
        echo "$GO_VERSION_OUTPUT"
        exit 1
    fi
    cd "$ROOT_DIR/backend"
    CONFIG_FILE="$CONFIG_FILE_VALUE" "$GO_CMD" run main.go migrate up
    cd "$ROOT_DIR"

elif [ "$MODE" = "dev" ]; then
    echo "=== Han Eap Simulator 启动脚本 (Dev 模式) ==="
    echo

    echo "🚀 启动后端开发服务器..."
    if [ -z "$GO_VERSION_OUTPUT" ] || ! $GO_CMD version >/dev/null 2>&1; then
        echo "❌ Go 工具链不可用，无法启动后端"
        echo "$GO_VERSION_OUTPUT"
        exit 1
    fi
    if [ ! -f "$FRONTEND_DIR/package.json" ]; then
        echo "❌ 未找到前端仓库: $FRONTEND_DIR"
        echo "可通过 FRONTEND_DIR 指定前端工作副本路径"
        exit 1
    fi

    cd "$ROOT_DIR/backend"
    BACKEND_LOG="/tmp/eap_backend_dev.log"
    CONFIG_FILE="$CONFIG_FILE_VALUE" DEV_MODE=1 LOG_DIR=./logs FRONTEND_DIST_DIR="$ROOT_DIR/resource" "$GO_CMD" run main.go > "$BACKEND_LOG" 2>&1 &
    BACKEND_PID=$!
    cd "$ROOT_DIR"

    echo "⏳ 等待后端启动..."
    sleep 2

    if ! kill -0 "$BACKEND_PID" 2>/dev/null; then
        echo "❌ 后端启动失败"
        echo "后端日志: $BACKEND_LOG"
        echo
        cat "$BACKEND_LOG"
        exit 1
    fi

    echo "✅ 后端已启动: http://localhost:8080"

    echo "🚀 启动前端开发服务器: $FRONTEND_DIR"
    trap 'kill "$BACKEND_PID" 2>/dev/null' EXIT INT TERM
    cd "$FRONTEND_DIR"
    VITE_CHECKLIST_TEMPLATE_URL="$CHECKLIST_TEMPLATE_URL" npm run dev
    cd "$ROOT_DIR"

    kill "$BACKEND_PID" 2>/dev/null

else
    echo "=== Han Eap Simulator 启动脚本 (生产模式) ==="
    echo

    APP_NAME=${APP_NAME:-"han_eap_simulator"}
    VERSION_RAW=${VERSION:-$(cat "$ROOT_DIR/VERSION" 2>/dev/null || echo "0.0.0")}
    VERSION_SLUG=$(printf '%s' "$VERSION_RAW" | tr '[:upper:]' '[:lower:]' | sed -E 's/^[[:space:]]+|[[:space:]]+$//g; s/[^a-z0-9._-]+/-/g; s/^-+|-+$//g')
    VERSION_LABEL="v${VERSION_SLUG#v}"
    PROD_DIR="$ROOT_DIR/out/${APP_NAME}-linux-${VERSION_LABEL}-amd64"
    PROD_CONFIG_FILE=${CONFIG_FILE:-"$PROD_DIR/config.env"}

    if [ ! -f "$PROD_DIR/$APP_NAME" ]; then
        echo "❌ 错误: 未找到编译产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    if [ ! -d "$PROD_DIR/frontend/dist" ]; then
        echo "❌ 错误: 未找到前端构建产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    echo "✅ 检查通过，开始启动..."
    echo
    echo "🚀 启动 Han Eap Simulator..."
    echo "访问地址: http://localhost:8080"
    echo "管理员账号: admin（新数据库首次打开 Web UI 时设置密码）"
    echo
    echo "💡 提示: 如果看到404错误，请检查assets文件是否正确加载"
    echo "按 Ctrl+C 停止服务"
    echo

    cd "$PROD_DIR"
    CONFIG_FILE="$PROD_CONFIG_FILE" "./$APP_NAME"
fi
