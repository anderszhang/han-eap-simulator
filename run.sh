#!/bin/bash

MODE=${1:-"prod"}
DB_PATH_VALUE=${DB_PATH:-"./database/eap.db"}
DB_KEY_VALUE=${DB_KEY:-"eap-simulator-2026"}

if [ "$MODE" = "migrate" ]; then
    echo "=== EAP Simulator 数据库迁移 ==="
    echo
    echo "📦 执行迁移..."
    echo "数据库: $DB_PATH_VALUE"
    echo
    cd backend
    DB_PATH="$DB_PATH_VALUE" DB_KEY="$DB_KEY_VALUE" go run main.go migrate up
    cd ..

elif [ "$MODE" = "dev" ]; then
    echo "=== EAP Simulator 启动脚本 (Dev 模式) ==="
    echo

    echo "🚀 启动后端开发服务器..."
    cd backend
    DB_PATH=./database/eap.db DB_KEY="$DB_KEY_VALUE" DEV_MODE=1 go run main.go &
    BACKEND_PID=$!
    cd ..

    echo "⏳ 等待后端启动..."
    sleep 2

    echo "🚀 启动前端开发服务器..."
    cd frontend
    npm run dev
    cd ..

    kill $BACKEND_PID 2>/dev/null

else
    echo "=== EAP Simulator 启动脚本 (生产模式) ==="
    echo

    if [ ! -f "out/eap-simulator" ]; then
        echo "❌ 错误: 未找到编译产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    if [ ! -d "out/frontend/dist" ]; then
        echo "❌ 错误: 未找到前端构建产物"
        echo "请先运行 ./build.sh 进行编译"
        exit 1
    fi

    echo "✅ 检查通过，开始启动..."
    echo
    echo "🚀 启动 EAP Simulator..."
    echo "访问地址: http://localhost:8080"
    echo "默认账号: admin/Forever211 | PXJ158/eap123"
    echo
    echo "💡 提示: 如果看到404错误，请检查assets文件是否正确加载"
    echo "按 Ctrl+C 停止服务"
    echo

    cd out
    DB_PATH=./database/eap.db ./eap-simulator
fi
