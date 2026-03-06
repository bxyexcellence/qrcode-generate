#!/bin/bash

# 前端启动脚本

echo "========================================="
echo "二维码生成工具 - 前端启动脚本"
echo "========================================="

# 检查Node.js是否安装
if ! command -v node &> /dev/null; then
    echo "❌ 错误: 未找到Node.js，请先安装Node.js 16+"
    exit 1
fi

echo "✓ Node.js版本: $(node -v)"
echo "✓ npm版本: $(npm -v)"

# 检查是否在frontend目录
if [ ! -f "package.json" ]; then
    echo "❌ 错误: 请在frontend目录下运行此脚本"
    exit 1
fi

# 检查node_modules是否存在
if [ ! -d "node_modules" ]; then
    echo ""
    echo "正在安装前端依赖（这可能需要几分钟）..."
    npm install
    
    if [ $? -ne 0 ]; then
        echo "❌ 依赖安装失败"
        exit 1
    fi
    
    echo "✓ 依赖安装完成"
    echo ""
else
    echo "✓ 依赖已安装"
    echo ""
fi

echo "正在启动前端开发服务器..."
echo "前端地址: http://localhost:3000"
echo ""
echo "按 Ctrl+C 停止服务"
echo "========================================="
echo ""

# 运行前端
npm start

