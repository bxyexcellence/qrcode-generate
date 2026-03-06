#!/bin/bash

# 后端启动脚本

echo "========================================="
echo "二维码生成工具 - 后端启动脚本"
echo "========================================="

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未找到Go，请先安装Go 1.21+"
    exit 1
fi

echo "✓ Go版本: $(go version)"

# 检查是否在backend目录
if [ ! -f "main.go" ]; then
    echo "❌ 错误: 请在backend目录下运行此脚本"
    exit 1
fi

# 检查配置文件
if [ -f "config.yaml" ]; then
    echo "✓ 检测到配置文件: config.yaml"
    echo "  配置将从文件加载（环境变量优先级更高）"
elif [ -f "config.yaml.example" ]; then
    echo "ℹ️  提示: 可以复制 config.yaml.example 为 config.yaml 来配置数据库和端口"
    echo "  当前使用环境变量或默认配置"
fi
echo ""

# 设置默认环境变量（如果未设置，配置文件会覆盖这些值）
export DB_HOST=${DB_HOST:-127.0.0.1}
export DB_PORT=${DB_PORT:-3306}
export DB_USER=${DB_USER:-root}
export DB_PASSWORD=${DB_PASSWORD:-}
export DB_NAME=${DB_NAME:-qrcode_db}
export SERVER_PORT=${SERVER_PORT:-8123}
export QRCODE_DIR=${QRCODE_DIR:-./qrcodes}

echo "当前配置（环境变量优先级最高）:"
echo "  Host: $DB_HOST"
echo "  Port: $DB_PORT"
echo "  User: $DB_USER"
echo "  Database: $DB_NAME"
echo "  Server Port: $SERVER_PORT"
echo ""

# 安装依赖并生成go.sum
echo "正在安装Go依赖..."
go mod tidy

if [ $? -ne 0 ]; then
    echo "❌ 依赖安装失败"
    exit 1
fi

echo "✓ 依赖安装完成"
echo ""

# 创建必要的目录
mkdir -p qrcodes
mkdir -p uploads

echo "正在启动后端服务..."
echo "服务地址: http://localhost:$SERVER_PORT"
echo ""
echo "按 Ctrl+C 停止服务"
echo "========================================="
echo ""

# 运行服务
go run main.go

