# 项目配置
APP_NAME = christmas-tree
VERSION = 1.0.0
BUILD_DIR = build
SRC_FILES = $(wildcard *.go)  # 或者指定具体文件 main.go

# Go 配置
GO = go
GO_FLAGS = -trimpath
LDFLAGS = -ldflags="-s -w -X main.Version=$(VERSION)"
CGO_ENABLED = 0  # 禁用CGO以获得更好的可移植性

# 目标平台配置
## macOS
DARWIN_AMD64 = darwin/amd64
DARWIN_ARM64 = darwin/arm64  # Apple Silicon

## Linux
LINUX_386 = linux/386
LINUX_AMD64 = linux/amd64
LINUX_ARM = linux/arm
LINUX_ARM64 = linux/arm64

## Windows
WINDOWS_386 = windows/386
WINDOWS_AMD64 = windows/amd64
WINDOWS_ARM = windows/arm
WINDOWS_ARM64 = windows/arm64

# 目标定义
TARGETS = \
	$(BUILD_DIR)/$(APP_NAME)-darwin-amd64 \
	$(BUILD_DIR)/$(APP_NAME)-darwin-arm64 \
	$(BUILD_DIR)/$(APP_NAME)-linux-386 \
	$(BUILD_DIR)/$(APP_NAME)-linux-amd64 \
	$(BUILD_DIR)/$(APP_NAME)-linux-arm \
	$(BUILD_DIR)/$(APP_NAME)-linux-arm64 \
	$(BUILD_DIR)/$(APP_NAME)-windows-386.exe \
	$(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe \
	$(BUILD_DIR)/$(APP_NAME)-windows-arm.exe \
	$(BUILD_DIR)/$(APP_NAME)-windows-arm64.exe

# 默认目标
.PHONY: all
all: clean setup build-all

# 清理构建目录
.PHONY: clean
clean:
	@echo "🧹 清理构建目录..."
	@rm -rf $(BUILD_DIR)
	@echo "✅ 清理完成"

# 创建构建目录
.PHONY: setup
setup:
	@echo "📁 创建构建目录..."
	@mkdir -p $(BUILD_DIR)
	@echo "✅ 目录准备就绪"

# 构建所有目标
.PHONY: build-all
build-all: $(TARGETS)
	@echo "🎉 所有平台构建完成！"
	@echo "📦 输出文件位于: $(BUILD_DIR)/"
	@echo "📋 生成的文件列表:"
	@ls -la $(BUILD_DIR)/

# 为圣诞树项目特殊优化的目标
.PHONY: christmas
christmas: clean setup
	@echo "🎄 为圣诞树项目构建..."
	@$(MAKE) darwin linux windows
	@echo "✅ 圣诞树程序构建完成！"

# 快速构建主要平台
.PHONY: quick
quick: clean setup
	@echo "⚡ 快速构建主要平台..."
	@$(MAKE) $(BUILD_DIR)/$(APP_NAME)-darwin-amd64
	@$(MAKE) $(BUILD_DIR)/$(APP_NAME)-darwin-arm64
	@$(MAKE) $(BUILD_DIR)/$(APP_NAME)-linux-amd64
	@$(MAKE) $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe
	@echo "✅ 快速构建完成"

# 各平台构建组
.PHONY: darwin
darwin: $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 $(BUILD_DIR)/$(APP_NAME)-darwin-arm64

.PHONY: linux
linux: $(BUILD_DIR)/$(APP_NAME)-linux-386 $(BUILD_DIR)/$(APP_NAME)-linux-amd64 $(BUILD_DIR)/$(APP_NAME)-linux-arm $(BUILD_DIR)/$(APP_NAME)-linux-arm64

.PHONY: windows
windows: $(BUILD_DIR)/$(APP_NAME)-windows-386.exe $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe $(BUILD_DIR)/$(APP_NAME)-windows-arm.exe $(BUILD_DIR)/$(APP_NAME)-windows-arm64.exe

# 单个平台构建规则
## macOS - Intel
$(BUILD_DIR)/$(APP_NAME)-darwin-amd64:
	@echo "🍎 构建 macOS Intel 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=darwin GOARCH=amd64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## macOS - Apple Silicon
$(BUILD_DIR)/$(APP_NAME)-darwin-arm64:
	@echo "🍎 构建 macOS Apple Silicon 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=darwin GOARCH=arm64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## Linux - 32位
$(BUILD_DIR)/$(APP_NAME)-linux-386:
	@echo "🐧 构建 Linux 32位 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=386 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## Linux - 64位
$(BUILD_DIR)/$(APP_NAME)-linux-amd64:
	@echo "🐧 构建 Linux 64位 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=amd64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## Linux - ARM
$(BUILD_DIR)/$(APP_NAME)-linux-arm:
	@echo "🐧 构建 Linux ARM 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=arm \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## Linux - ARM64
$(BUILD_DIR)/$(APP_NAME)-linux-arm64:
	@echo "🐧 构建 Linux ARM64 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=arm64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)
	@chmod +x $@

## Windows - 32位
$(BUILD_DIR)/$(APP_NAME)-windows-386.exe:
	@echo "🪟 构建 Windows 32位 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=windows GOARCH=386 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)

## Windows - 64位
$(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe:
	@echo "🪟 构建 Windows 64位 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=windows GOARCH=amd64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)

## Windows - ARM
$(BUILD_DIR)/$(APP_NAME)-windows-arm.exe:
	@echo "🪟 构建 Windows ARM 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=windows GOARCH=arm \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)

## Windows - ARM64
$(BUILD_DIR)/$(APP_NAME)-windows-arm64.exe:
	@echo "🪟 构建 Windows ARM64 版本..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=windows GOARCH=arm64 \
		$(GO) build $(GO_FLAGS) $(LDFLAGS) -o $@ $(SRC_FILES)

# 测试单个构建的可执行文件
.PHONY: test-darwin
test-darwin: $(BUILD_DIR)/$(APP_NAME)-darwin-amd64
	@echo "🧪 测试 macOS 版本..."
	@if [ "$$(uname -s)" = "Darwin" ]; then \
		./$(BUILD_DIR)/$(APP_NAME)-darwin-amd64 --version || true; \
	else \
		echo "⚠️  当前不是 macOS 系统，跳过执行测试"; \
	fi

.PHONY: test-linux
test-linux: $(BUILD_DIR)/$(APP_NAME)-linux-amd64
	@echo "🧪 测试 Linux 版本..."
	@if [ "$$(uname -s)" = "Linux" ]; then \
		./$(BUILD_DIR)/$(APP_NAME)-linux-amd64 --version || true; \
	else \
		echo "⚠️  当前不是 Linux 系统，跳过执行测试"; \
	fi

# 压缩构建结果以减小体积
.PHONY: compress
compress: build-all
	@echo "📦 压缩构建结果..."
	@cd $(BUILD_DIR) && \
		for f in *; do \
			if [ -x "$$f" ] || [ "$${f##*.}" = "exe" ]; then \
				echo "压缩 $$f..."; \
				gzip -k "$$f" 2>/dev/null || true; \
			fi; \
		done
	@echo "✅ 压缩完成"

# 显示构建信息
.PHONY: info
info:
	@echo "📊 构建配置信息:"
	@echo "   项目名称: $(APP_NAME)"
	@echo "   版本: $(VERSION)"
	@echo "   Go 版本: $$($(GO) version)"
	@echo "   目标平台数: $$(echo $(TARGETS) | wc -w)"
	@echo "   源码文件: $(SRC_FILES)"

# 帮助信息
.PHONY: help
help:
	@echo "🎄 Go 项目交叉编译 Makefile 🎄"
	@echo ""
	@echo "使用方法: make [目标]"
	@echo ""
	@echo "可用目标:"
	@echo "  all          # 清理并构建所有平台 (默认)"
	@echo "  clean        # 清理构建目录"
	@echo "  setup        # 创建构建目录"
	@echo "  build-all    # 构建所有平台"
	@echo "  christmas    # 为圣诞树项目构建主要平台"
	@echo "  quick        # 快速构建主要平台"
	@echo ""
	@echo "  darwin       # 构建所有 macOS 版本"
	@echo "  linux        # 构建所有 Linux 版本"
	@echo "  windows      # 构建所有 Windows 版本"
	@echo ""
	@echo "  compress     # 压缩构建结果"
	@echo "  test-darwin  # 测试 macOS 版本"
	@echo "  test-linux   # 测试 Linux 版本"
	@echo "  info         # 显示构建信息"
	@echo "  help         # 显示此帮助信息"
	@echo ""
	@echo "示例:"
	@echo "  make christmas   # 构建圣诞树程序"
	@echo "  make quick       # 快速构建常用平台"
	@echo "  make clean       # 清理项目"
