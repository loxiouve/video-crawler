#!/bin/bash

# TMOOC 爬虫启动脚本

set -e

echo "================================"
echo "  TMOOC 视频爬虫启动脚本"
echo "================================"
echo ""

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未检测到 Go 环境"
    echo "请先安装 Go 1.21 或更高版本"
    echo "访问: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go 版本: $(go version)"
echo ""

# 检查配置文件
if [ ! -f "config/config.yaml" ]; then
    echo "⚠️  警告: 未找到配置文件"
    echo "正在从模板创建配置文件..."
    cp config/config.example.yaml config/config.yaml
    echo "✅ 配置文件已创建: config/config.yaml"
    echo ""
    echo "请编辑配置文件，填入你的账号信息："
    echo "  vim config/config.yaml"
    echo "  或"
    echo "  nano config/config.yaml"
    echo ""
    exit 0
fi

echo "✅ 配置文件已找到"
echo ""

# 检查依赖
if [ ! -f "go.sum" ]; then
    echo "📦 正在安装依赖..."
    go mod download
    go mod tidy
    echo "✅ 依赖安装完成"
    echo ""
fi

# 创建必要的目录
mkdir -p downloads
mkdir -p logs

echo "🚀 启动爬虫..."
echo ""

# 运行程序
go run cmd/main.go "$@"
