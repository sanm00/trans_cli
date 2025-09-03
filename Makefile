.PHONY: build install clean test help

# 默认目标
.DEFAULT_GOAL := build

# 构建可执行文件
build:
	@echo "构建翻译CLI工具..."
	go build -o trans main.go
	@echo "构建完成: ./trans"

# 安装到系统路径
install: build
	@echo "安装到系统路径..."
	sudo cp trans /usr/local/bin/
	@echo "安装完成，现在可以使用 'trans' 命令"

# 清理构建文件
clean:
	@echo "清理构建文件..."
	rm -f trans
	@echo "清理完成"

# 运行测试
test:
	@echo "运行测试..."
	go test ./...

# 安装依赖
deps:
	@echo "安装依赖..."
	go mod tidy
	@echo "依赖安装完成"

# 显示帮助信息
help:
	@echo "可用的命令:"
	@echo "  build   - 构建可执行文件"
	@echo "  install - 安装到系统路径"
	@echo "  clean   - 清理构建文件"
	@echo "  test    - 运行测试"
	@echo "  deps    - 安装依赖"
	@echo "  help    - 显示此帮助信息"
