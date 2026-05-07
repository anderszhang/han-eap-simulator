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

# 创建输出目录
echo "📁 创建输出目录..."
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

# 构建后端
echo "🔧 构建后端..."
cd backend
go build -o ../out/eap-simulator .
cd ..

if [ ! -f "out/eap-simulator" ]; then
    echo "❌ 后端构建失败"
    exit 1
fi

echo "✅ 后端构建成功"
echo 
# 复制数据库目录到构建输出
echo "📋 复制数据库目录..."
mkdir -p out/eap-simulator/database 2>/dev/null || true
cp -r backend/database out/eap-simulator/database 2>/dev/null || true
echo "✅ 数据库目录复制成功"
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
# 将前端文件复制到输出目录
echo "📋 复制前端文件到 out 目录..."
mkdir -p out/frontend 2>/dev/null || true
cp -r frontend/dist out/frontend/
echo "✅ 前端文件复制成功"
echo
# 复制 VERSION 文件
echo "📋 复制 VERSION 文件..."
cp VERSION out/
echo "✅ VERSION 文件复制成功"
echo
echo "🎉 构建完成！编译产物已保存到 out/ 目录"