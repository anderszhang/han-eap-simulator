#!/bin/bash

echo "=== 测试 Composition API 更新 ==="
echo

# 检查构建是否成功
if [ ! -f "eap-simulator" ]; then
    echo "❌ Go应用构建失败"
    exit 1
fi

if [ ! -d "frontend/dist" ]; then
    echo "❌ 前端构建失败"
    exit 1
fi

echo "✅ 应用构建成功"
echo

# 检查文件中的Composition API语法
echo "检查Composition API语法:"

# 检查LoginPage.vue
if grep -q "script setup" frontend/src/components/LoginPage.vue; then
    echo "✅ LoginPage.vue 使用 <script setup>"
else
    echo "❌ LoginPage.vue 未使用 <script setup>"
fi

if grep -q "ref(" frontend/src/components/LoginPage.vue; then
    echo "✅ LoginPage.vue 使用 ref() 响应式变量"
else
    echo "❌ LoginPage.vue 未使用 ref()"
fi

if grep -q "useRouter" frontend/src/components/LoginPage.vue; then
    echo "✅ LoginPage.vue 使用 useRouter()"
else
    echo "❌ LoginPage.vue 未使用 useRouter()"
fi

# 检查SuccessPage.vue
if grep -q "script setup" frontend/src/components/SuccessPage.vue; then
    echo "✅ SuccessPage.vue 使用 <script setup>"
else
    echo "❌ SuccessPage.vue 未使用 <script setup>"
fi

if grep -q "onMounted" frontend/src/components/SuccessPage.vue; then
    echo "✅ SuccessPage.vue 使用 onMounted()"
else
    echo "❌ SuccessPage.vue 未使用 onMounted()"
fi

echo
echo "🎉 Composition API 更新完成！"
echo "现在可以运行 ./eap-simulator 启动应用测试功能"