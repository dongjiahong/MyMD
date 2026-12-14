GO ?= /usr/local/go/bin/go
export CGO_ENABLED := 0
export GOTOOLCHAIN := local

ifneq ($(wildcard $(CURDIR)/.gomodcache),)
export GOMODCACHE := $(CURDIR)/.gomodcache
endif

APP_NAME   := MyMD
BIN        := mymd
VERSION    := $(shell sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -n1)
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS    := -s -w -X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildDate=$(BUILD_DATE)

.DEFAULT_GOAL := help

.PHONY: help version dev build bundle dmg install test check clean release

help: ## 显示帮助信息与所有可用命令
	@echo "$(APP_NAME) 构建与发布命令："
	@echo ""
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36mmake %-12s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "示例："
	@echo "  make build                 编译本地二进制 ./$(BIN)"
	@echo "  make install               打包并安装 $(APP_NAME).app 到 /Applications"
	@echo "  make release v=0.0.1       更新版本、构建双架构安装包并发布 GitHub Release"

version: ## 显示当前应用版本、Git 提交与最新标签
	@echo "App Version : v$(VERSION)"
	@echo "Git Commit  : $(COMMIT)"
	@echo "Latest Tag  : $$(git describe --tags --abbrev=0 2>/dev/null || echo '无')"

dev: ## 本地直接运行 MyMD
	$(GO) run ./cmd/mymd

build: ## 编译单文件二进制 ./mymd
	$(GO) build -ldflags="$(LDFLAGS)" -o $(BIN) ./cmd/mymd

bundle: ## 构建原生 macOS 应用包 dist/MyMD.app
	./scripts/bundle.sh

dmg: ## 打包 macOS 安装镜像 dist/MyMD-v<ver>-darwin-<arch>.dmg
	./scripts/bundle.sh --dmg

install: ## 构建并安装 MyMD.app 到 /Applications
	./scripts/install.sh --rebuild

test: ## 运行单元测试
	$(GO) test -v ./internal/app

check: ## 运行静态检查 (go vet) 与单元测试
	$(GO) vet ./cmd/... ./internal/app/... ./internal/editor/...
	$(GO) test ./internal/app

clean: ## 清理本地编译与打包产物
	rm -rf $(BIN) dist/

release: ## 发布新版本到 GitHub Release（用法：make release v=0.0.1）
	@if [ -z "$(v)" ]; then \
		echo "请指定版本号，例如：make release v=0.0.1"; \
		exit 1; \
	fi
	./scripts/release.sh "$(v)"
