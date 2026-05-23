#!/bin/bash

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -f "$ROOT_DIR/.env.local" ]; then
    set -a
    . "$ROOT_DIR/.env.local"
    set +a
fi

FRONTEND_DIR=${FRONTEND_DIR:-"$ROOT_DIR/../hh-eap-simulator-community"}
MODE=${1:-"prod"}
DB_PATH_VALUE=${DB_PATH:-"./database/eap.db"}
DB_KEY_VALUE=${DB_KEY:-""}

if [ "$MODE" != "migrate" ] && [ -z "$JWT_SECRET" ]; then
    echo "错误: 必须设置 JWT_SECRET（至少 32 个字符）"
    echo "新数据库首次启动还必须设置 INITIAL_ADMIN_PASSWORD（至少 12 个字符）"
    exit 1
fi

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
    echo "=== HH EAP Simulator 数据库迁移 ==="
    echo
    echo "📦 执行迁移..."
    echo "数据库: $DB_PATH_VALUE"
    echo
    if [ -z "$GO_VERSION_OUTPUT" ] || ! $GO_CMD version >/dev/null 2>&1; then
        echo "❌ Go 工具链不可用，无法执行迁移"
        echo "$GO_VERSION_OUTPUT"
        exit 1
    fi
    cd "$ROOT_DIR/backend"
    DB_PATH="$DB_PATH_VALUE" DB_KEY="$DB_KEY_VALUE" "$GO_CMD" run main.go migrate up
    cd "$ROOT_DIR"

elif [ "$MODE" = "dev" ]; then
    echo "=== HH EAP Simulator 启动脚本 (Dev 模式) ==="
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
    DB_PATH="$DB_PATH_VALUE" DB_KEY="$DB_KEY_VALUE" DEV_MODE=1 LOG_DIR=./logs "$GO_CMD" run main.go > "$BACKEND_LOG" 2>&1 &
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
    npm run dev
    cd "$ROOT_DIR"

    kill "$BACKEND_PID" 2>/dev/null

else
    echo "=== HH EAP Simulator 启动脚本 (生产模式) ==="
    echo

    if [ ! -f "$ROOT_DIR/out/hh_eap_simualator" ]; then
        echo "❌ 错误: 未找到编译产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    if [ ! -d "$ROOT_DIR/out/frontend/dist" ]; then
        echo "❌ 错误: 未找到前端构建产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    echo "✅ 检查通过，开始启动..."
    echo
    echo "🚀 启动 HH EAP Simulator..."
    echo "访问地址: http://localhost:8080"
    echo "管理员账号: ${INITIAL_ADMIN_USERNAME:-admin}（密码由 INITIAL_ADMIN_PASSWORD 在首次初始化时设置）"
    echo
    echo "💡 提示: 如果看到404错误，请检查assets文件是否正确加载"
    echo "按 Ctrl+C 停止服务"
    echo

    cd "$ROOT_DIR/out"
    DB_PATH=./database/eap.db DB_KEY="$DB_KEY_VALUE" ./hh_eap_simualator
fi
