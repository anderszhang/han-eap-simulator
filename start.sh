#!/bin/bash

echo "=== EAP Simulator 测试脚本 ==="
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

echo "✅ 前端构建成功"
echo

# 构建后端
echo "🔧 构建后端..."
go build -o eap-simulator .

if [ ! -f "eap-simulator" ]; then
    echo "❌ 后端构建失败"
    exit 1
fi

echo "✅ 后端构建成功"
echo

echo "🚀 启动 EAP Simulator..."
echo "访问地址: http://localhost:8080"
echo "默认账号: admin/123456"
echo
echo "💡 提示: 如果看到404错误，请检查assets文件是否正确加载"
echo "按 Ctrl+C 停止服务"
echo

# 启动应用
./eap-simulator