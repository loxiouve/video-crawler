# TMOOC 爬虫 Makefile

.PHONY: all build run clean install help

# 默认目标
all: build

# 编译项目
build:
	@echo "🔨 编译项目..."
	@go build -o tmooc-crawler cmd/main.go
	@echo "✅ 编译完成！"

# 运行项目
run:
	@echo "🚀 运行爬虫..."
	@go run cmd/main.go

# 安装依赖
install:
	@echo "📦 安装依赖..."
	@go mod download
	@go mod tidy
	@echo "✅ 依赖安装完成！"

# 清理编译文件
clean:
	@echo "🧹 清理编译文件..."
	@rm -f tmooc-crawler
	@rm -rf downloads/*
	@rm -rf logs/*
	@rm -f cookies.json
	@echo "✅ 清理完成！"

# 格式化代码
fmt:
	@echo "💅 格式化代码..."
	@go fmt ./...
	@echo "✅ 格式化完成！"

# 代码检查
lint:
	@echo "🔍 代码检查..."
	@go vet ./...
	@echo "✅ 检查完成！"

# 测试
test:
	@echo "🧪 运行测试..."
	@go test -v ./...
	@echo "✅ 测试完成！"

# 帮助信息
help:
	@echo "TMOOC 爬虫 Makefile 使用说明"
	@echo ""
	@echo "可用命令:"
	@echo "  make build    - 编译项目"
	@echo "  make run      - 运行爬虫"
	@echo "  make install  - 安装依赖"
	@echo "  make clean    - 清理编译文件和下载内容"
	@echo "  make fmt      - 格式化代码"
	@echo "  make lint     - 代码检查"
	@echo "  make test     - 运行测试"
	@echo "  make help     - 显示此帮助信息"
