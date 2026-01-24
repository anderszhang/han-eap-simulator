#!/bin/bash

echo "=== 测试静态文件配置 ==="
echo

# 检查文件是否存在
if [ ! -f "frontend/dist/assets/index-31ad89bb.js" ]; then
    echo "❌ JS文件不存在"
    exit 1
fi

if [ ! -f "frontend/dist/assets/index-bd4a7961.css" ]; then
    echo "❌ CSS文件不存在"
    exit 1
fi

echo "✅ 静态文件存在"
echo

# 检查Go应用
if [ ! -f "eap-simulator" ]; then
    echo "❌ Go应用未构建"
    echo "运行: go build -o eap-simulator ."
    exit 1
fi

echo "✅ Go应用已构建"
echo

# 检查HTML内容
JS_PATH=$(grep -o 'src="/assets/[^"]*"' frontend/dist/index.html | cut -d'"' -f2)
CSS_PATH=$(grep -o 'href="/assets/[^"]*"' frontend/dist/index.html | cut -d'"' -f2)

echo "HTML中的资源路径:"
echo "JS: $JS_PATH"
echo "CSS: $CSS_PATH"
echo

# 检查文件是否匹配
if [ ! -f "frontend/dist$JS_PATH" ]; then
    echo "❌ JS文件路径不匹配: frontend/dist$JS_PATH"
    exit 1
fi

if [ ! -f "frontend/dist$CSS_PATH" ]; then
    echo "❌ CSS文件路径不匹配: frontend/dist$CSS_PATH"
    exit 1
fi

echo "✅ 静态文件路径匹配"
echo

echo "🎉 静态文件配置检查完成！"
echo "现在可以运行 ./eap-simulator 启动应用"