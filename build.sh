#!/bin/bash

# 二维码生成系统 - 构建脚本
# 此脚本将前端构建产物打包到后端，实现单域部署

set -e  # 遇到错误立即退出

echo "=========================================="
echo "开始构建二维码生成系统"
echo "=========================================="

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# 1. 构建前端
echo ""
echo "步骤 1/3: 构建前端应用..."
cd frontend

# 检查 node_modules 是否存在
if [ ! -d "node_modules" ]; then
    echo "检测到 node_modules 不存在，正在安装依赖..."
    if command -v pnpm &> /dev/null; then
        pnpm install
    elif command -v npm &> /dev/null; then
        npm install
    else
        echo "错误: 未找到 pnpm 或 npm，请先安装 Node.js"
        exit 1
    fi
fi

# 执行构建（使用生产环境配置）
# React 会自动使用 .env.production 文件
echo "使用生产环境配置构建前端..."
if command -v pnpm &> /dev/null; then
    pnpm run build
else
    npm run build
fi

if [ ! -d "build" ]; then
    echo "错误: 前端构建失败，build 目录不存在"
    exit 1
fi

echo "✓ 前端构建完成"
cd ..

# 2. 复制前端构建产物到后端
echo ""
echo "步骤 2/3: 复制前端构建产物到后端..."

# 创建后端 static 目录（如果不存在）
STATIC_DIR="backend/static"
if [ -d "$STATIC_DIR" ]; then
    echo "清理旧的静态文件..."
    rm -rf "$STATIC_DIR"
fi

mkdir -p "$STATIC_DIR"

# 复制构建产物
cp -r frontend/build/* "$STATIC_DIR/"

echo "✓ 前端构建产物已复制到 $STATIC_DIR"

# 3. 编译后端（可选）
echo ""
echo "步骤 3/3: 编译后端程序..."

cd backend

# 检查配置文件
if [ -f "config.yaml" ]; then
    echo "✓ 检测到配置文件: config.yaml"
    echo "  配置将从文件加载（环境变量优先级更高）"
elif [ -f "config.yaml.example" ]; then
    echo "ℹ️  提示: 可以复制 config.yaml.example 为 config.yaml 来配置数据库和端口"
    echo "  当前将使用环境变量或默认配置"
fi

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "警告: 未找到 Go 编译器，跳过后端编译"
    echo "你可以稍后手动运行: cd backend && go build -o qrcode-generate"
    cd ..
else
    # 编译后端（设置生产环境）
    echo "设置生产环境并编译后端..."
    ENV=production go build -o qrcode-generate .
    
    if [ -f "qrcode-generate" ]; then
        echo "✓ 后端编译完成: backend/qrcode-generate"
    else
        echo "警告: 后端编译可能失败，请检查错误信息"
    fi
    cd ..
fi

echo ""
echo "=========================================="
echo "构建完成！"
echo "=========================================="
echo ""
echo "下一步："
echo "1. 确保 MySQL 数据库已启动并配置正确"
echo ""
echo "2. 配置数据库和端口（两种方式，任选其一）："
echo ""
echo "   方式一：使用配置文件（推荐）"
echo "   cd backend"
echo "   cp config.yaml.example config.yaml"
echo "   # 编辑 config.yaml，修改数据库和端口配置"
echo ""
echo "   方式二：使用环境变量"
echo "   export DB_HOST=127.0.0.1"
echo "   export DB_PORT=3306"
echo "   export DB_USER=root"
echo "   export DB_PASSWORD=your_password"
echo "   export DB_NAME=qrcode_db"
echo "   export SERVER_PORT=8080"
echo "   export ENV=production"
echo ""
echo "   注意：环境变量优先级高于配置文件"
echo ""
echo "3. 运行后端服务:"
echo "   cd backend && ENV=production ./qrcode-generate"
echo "   或者: cd backend && ENV=production go run main.go"
echo ""
echo "访问应用: http://localhost:8080"
echo ""
echo "注意："
echo "- 开发环境：前端运行在 localhost:3000，后端运行在 localhost:8080"
echo "- 生产环境：前端和后端都在 localhost:8080（同域部署）"
echo ""

