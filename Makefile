# 专利通知书管理系统 API Makefile

.PHONY: all build build-api clean run run-api test deps help

# 默认目标
all: build

# 编译API服务器版本
build: build-api

# 编译API服务器版本
build-api:
	@echo "编译API服务器版本..."
	go build -o patent-api .

# 运行API服务器版本
run-api: build-api
	@echo "启动API服务器..."
	./patent-api

# 运行API服务器（不重新编译）
run:
	@echo "启动API服务器..."
	./patent-api

# 安装依赖
deps:
	@echo "安装Go依赖..."
	go mod tidy
	go mod download

# 测试
test:
	@echo "运行测试..."
	go test ./...

# 清理编译文件
clean:
	@echo "清理编译文件..."
	rm -f patent-api
	rm -f *.db
	rm -rf uploads/*
	rm -rf output/*

# 创建发布包
release: clean build
	@echo "创建发布包..."
	mkdir -p release
	cp patent-api release/
	cp README.md release/
	@echo "发布包已创建在 release/ 目录"

# 显示帮助信息
help:
	@echo "专利通知书管理系统 API - 可用命令:"
	@echo ""
	@echo "  make build      - 编译API服务器版本"
	@echo "  make build-api  - 编译API服务器版本"
	@echo "  make run-api    - 编译并运行API服务器"
	@echo "  make run        - 运行API服务器（不重新编译）"
	@echo "  make deps       - 安装Go依赖"
	@echo "  make test       - 运行测试"
	@echo "  make clean      - 清理编译文件"
	@echo "  make release    - 创建发布包"
	@echo "  make help       - 显示此帮助信息"
	@echo ""
	@echo "API版本特性:"
	@echo "  - RESTful API接口"
	@echo "  - 支持SQLite和MySQL数据库"
	@echo "  - 命令行界面"
	@echo "  - 适合服务器部署"
	@echo "  - JSON格式数据交换" 