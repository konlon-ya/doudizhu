#!/bin/bash

echo "🃏 斗地主游戏 - 启动脚本"
echo "========================"

# 检查 Go 是否安装
if ! command -v go &> /dev/null
then
    echo "❌ 错误: 未检测到 Go，请先安装 Go 1.21+"
    exit 1
fi

echo "✅ Go 版本: $(go version)"

# 进入后端目录
cd backend

# 下载依赖
echo ""
echo "📦 下载依赖..."
go mod download

# 启动服务器
echo ""
echo "🚀 启动服务器..."
echo "访问地址: http://localhost:8080"
echo "按 Ctrl+C 停止服务器"
echo ""

go run main.go
