# DataX Admin Makefile

# 变量定义
BINARY_NAME=datax-admin
MAIN_PACKAGE=./
DIST_DIR=./bin
FRONTEND_DIR=./web
DOCKER_IMAGE=datax-admin
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date '+%Y-%m-%d %H:%M:%S')
COMMIT_HASH=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS=-ldflags "-X 'main.Version=$(VERSION)' -X 'main.BuildTime=$(BUILD_TIME)' -X 'main.CommitHash=$(COMMIT_HASH)'"
# 开发运行参数（BACKEND_PORT 默认从 config.yaml 的 server.port 解析，回退为 28080）
BACKEND_PORT?=
BACKEND_START_TIMEOUT?=60

# Docker Hub 用户名，可以通过环境变量设置或在命令行传入
DOCKER_USERNAME?=lisongyu
# Docker 镜像内置的默认配置模板（切勿默认打包本地含凭据的 config.yaml）
CONFIG_FILE?=./config-mysql.yaml

# DataX 通过 Git submodule 引入，构建时在本地编译，二进制不提交到仓库。
# 首次使用：git submodule update --init --recursive
# 更新版本：git submodule update --remote third_party/go-datax
DATAX_REPO_DIR=third_party/go-datax
DATAX_DIR=./datax
DATAX_PLATFORMS=darwin-arm64 linux-amd64 linux-arm64

# Go 环境变量
export GO111MODULE=on
export CGO_ENABLED=0

# 颜色定义
BLUE=\033[0;34m
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

# 默认目标
.PHONY: all
all: clean build

# 帮助信息
.PHONY: help
help:
	@echo -e "$(BLUE)DataX Admin Makefile$(NC)"
	@echo ""
	@echo "使用方法:"
	@echo "  make [目标]"
	@echo ""
	@echo "目标:"
	@echo "  all             清理并构建项目 (默认)"
	@echo "  build           构建后端可执行文件 (Linux AMD64)"
	@echo "  build-arm64     构建后端可执行文件 (Linux ARM64)"
	@echo "  build-frontend  构建前端"
	@echo "  submodule       初始化 DataX submodule"
	@echo "  datax           初始化 submodule 并构建 DataX（三平台）"
	@echo "  datax-clean     清理本地 DataX 构建产物"
	@echo "  clean           清理构建产物"
	@echo "  test            运行后端单元测试"
	@echo "  lint            运行 go vet 与 golangci-lint"
	@echo "  sec             安全扫描（gosec + govulncheck）"
	@echo "  run             先启动后端，待就绪后再启动前端"
	@echo "  docker          构建Docker镜像 (AMD64)"
	@echo "  docker-arm64    构建Docker镜像 (ARM64)"
	@echo "  docker-all      构建所有架构的Docker镜像"
	@echo "  docker-push     推送多架构Docker镜像并创建latest标签"
	@echo "  docker-run      运行AMD64版本的Docker容器"
	@echo "  docker-run-arm64 运行ARM64版本的Docker容器"
	@echo "  help            显示帮助信息"
	@echo ""
	@echo "示例:"
	@echo "  make build"
	@echo "  make datax"
	@echo "  make docker VERSION=v1.0.0"
	@echo "  make docker-arm64 VERSION=v1.0.0"
	@echo "  make docker-all VERSION=v1.0.0"
	@echo "  make docker-push DOCKER_USERNAME=lisongyu VERSION=v1.0.0"
	@echo "  make docker-run"
	@echo "  make docker-run-arm64"
	@echo ""

# 创建目录
$(DIST_DIR):
	mkdir -p $(DIST_DIR)

# 清理
.PHONY: clean
clean:
	@echo -e "$(YELLOW)清理构建产物...$(NC)"
	rm -rf $(DIST_DIR)
	@echo -e "$(GREEN)清理完成$(NC)"

# 测试
.PHONY: test
test:
	@echo -e "$(YELLOW)运行后端单元测试...$(NC)"
	go test ./...

# 静态检查
.PHONY: lint
lint:
	@echo -e "$(YELLOW)运行 go vet...$(NC)"
	go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo -e "$(YELLOW)运行 golangci-lint...$(NC)"; \
		golangci-lint run ./...; \
	else \
		echo -e "$(YELLOW)golangci-lint 未安装，已跳过。$(NC)"; \
	fi

# 安全扫描
# 说明：用 go run 现场构建扫描器，避免本机预装的旧版本与当前 Go 工具链不兼容。
# gosec 的 G201/G202 规则专门检查 SQL 拼接/注入问题。
.PHONY: sec
sec:
	@echo -e "$(YELLOW)运行 gosec（含 SQL 注入规则 G201/G202）...$(NC)"
	go run github.com/securego/gosec/v2/cmd/gosec@latest ./...
	@echo -e "$(YELLOW)运行 govulncheck（依赖漏洞）...$(NC)"
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# 运行应用（先启动后端，待就绪后再启动前端）
.PHONY: run
run:
	@set -eu; \
	PORT="$(BACKEND_PORT)"; \
	if [ -z "$$PORT" ] && [ -f config.yaml ]; then \
		PORT=$$(awk '/^server:[[:space:]]*$$/ { in_server=1; next } /^[^[:space:]#]/ { in_server=0 } in_server && /^[[:space:]]+port:/ { sub(/#.*/, ""); sub(/^[^:]*:[[:space:]]*/, ""); gsub(/["'\''[:space:]]/, ""); sub(/^.*:/, ""); print; exit }' config.yaml); \
	fi; \
	PORT=$${PORT:-28080}; \
	BASE_PATH=""; \
	if [ -f config.yaml ]; then \
		BASE_PATH=$$(awk '/^server:[[:space:]]*$$/ { in_server=1; next } /^[^[:space:]#]/ { in_server=0 } in_server && /^[[:space:]]+base_path:/ { sub(/#.*/, ""); sub(/^[^:]*:[[:space:]]*/, ""); gsub(/["'\''[:space:]]/, ""); sub(/\/+$$/, ""); print; exit }' config.yaml); \
	fi; \
	if [ -n "$$BASE_PATH" ] && [ "$${BASE_PATH#/}" = "$$BASE_PATH" ]; then \
		BASE_PATH="/$$BASE_PATH"; \
	fi; \
	HEALTH_PATH="$${BASE_PATH}/api/v1/ping"; \
	TIMEOUT="$(BACKEND_START_TIMEOUT)"; \
	BACKEND_PID=""; \
	TMP_BIN=""; \
	CLEANED=0; \
	cleanup() { \
		if [ "$$CLEANED" -eq 1 ]; then return; fi; \
		CLEANED=1; \
		if [ -n "$$BACKEND_PID" ] && kill -0 "$$BACKEND_PID" 2>/dev/null; then \
			printf '$(YELLOW)正在停止后端服务 (PID: %s)...$(NC)\n' "$$BACKEND_PID"; \
			kill "$$BACKEND_PID" 2>/dev/null || true; \
			WAIT_I=0; \
			while kill -0 "$$BACKEND_PID" 2>/dev/null && [ "$$WAIT_I" -lt 5 ]; do \
				sleep 1; \
				WAIT_I=$$((WAIT_I + 1)); \
			done; \
			if kill -0 "$$BACKEND_PID" 2>/dev/null; then \
				kill -9 "$$BACKEND_PID" 2>/dev/null || true; \
			fi; \
			wait "$$BACKEND_PID" 2>/dev/null || true; \
		fi; \
		if [ -n "$$TMP_BIN" ] && [ -f "$$TMP_BIN" ]; then \
			rm -f "$$TMP_BIN"; \
		fi; \
	}; \
	trap cleanup EXIT; \
	trap 'cleanup; exit 130' INT; \
	trap 'cleanup; exit 143' TERM; \
	if command -v curl >/dev/null 2>&1; then \
		if curl -fsS --max-time 1 "http://127.0.0.1:$${PORT}$${HEALTH_PATH}" >/dev/null 2>&1; then \
			printf '$(RED)端口 %s 已有服务在运行，请先停止已有服务后再执行 make run$(NC)\n' "$$PORT"; \
			exit 1; \
		fi; \
	elif command -v nc >/dev/null 2>&1; then \
		if nc -z 127.0.0.1 "$$PORT" >/dev/null 2>&1; then \
			printf '$(RED)端口 %s 已被占用，请先释放端口后再执行 make run$(NC)\n' "$$PORT"; \
			exit 1; \
		fi; \
	fi; \
	TMP_BIN=$$(mktemp "$${TMPDIR:-/tmp}/$(BINARY_NAME)-dev.XXXXXX"); \
	printf '$(YELLOW)编译后端开发二进制...$(NC)\n'; \
	(cd "$(MAIN_PACKAGE)" && go build -o "$$TMP_BIN" .); \
	printf '$(YELLOW)启动后端服务 (端口 %s)...$(NC)\n' "$$PORT"; \
	"$$TMP_BIN" & \
	BACKEND_PID=$$!; \
	ELAPSED=0; \
	READY=0; \
	while [ "$$ELAPSED" -lt "$$TIMEOUT" ]; do \
		if ! kill -0 "$$BACKEND_PID" 2>/dev/null; then \
			wait "$$BACKEND_PID" 2>/dev/null || true; \
			printf '$(RED)后端服务启动失败，已中止启动前端$(NC)\n'; \
			exit 1; \
		fi; \
		if command -v curl >/dev/null 2>&1; then \
			if curl -fsS --max-time 2 "http://127.0.0.1:$${PORT}$${HEALTH_PATH}" >/dev/null 2>&1; then \
				READY=1; \
				break; \
			fi; \
		elif command -v nc >/dev/null 2>&1; then \
			if nc -z 127.0.0.1 "$$PORT" >/dev/null 2>&1; then \
				READY=1; \
				break; \
			fi; \
		else \
			printf '$(RED)未找到 curl 或 nc，无法检测后端启动状态$(NC)\n'; \
			exit 1; \
		fi; \
		sleep 1; \
		ELAPSED=$$((ELAPSED + 1)); \
	done; \
	if [ "$$READY" -ne 1 ] || ! kill -0 "$$BACKEND_PID" 2>/dev/null; then \
		printf '$(RED)等待后端服务启动超时 (%ss)，已中止启动前端$(NC)\n' "$$TIMEOUT"; \
		exit 1; \
	fi; \
	printf '$(GREEN)后端服务已就绪: http://localhost:%s (健康检查: %s)$(NC)\n' "$$PORT" "$$HEALTH_PATH"; \
	printf '$(YELLOW)启动前端服务...$(NC)\n'; \
	printf '$(GREEN)前端访问地址: http://localhost:3000/datax/$(NC)\n'; \
	(cd "$(FRONTEND_DIR)" && pnpm dev)


# 构建前端
.PHONY: build-frontend
build-frontend:
	@echo -e "$(YELLOW)构建前端...$(NC)"
	cd $(FRONTEND_DIR) && pnpm install && pnpm run build;
	@echo -e "$(GREEN)前端构建完成$(NC)"

# 初始化 DataX submodule
.PHONY: submodule
submodule:
	@echo -e "$(YELLOW)初始化 DataX submodule...$(NC)"
	git submodule update --init --recursive $(DATAX_REPO_DIR)

# 从 submodule 源码构建 DataX 可执行文件（不提交到仓库）
.PHONY: datax
datax: submodule
	@echo -e "$(YELLOW)从 $(DATAX_REPO_DIR) 构建 DataX...$(NC)"
	@mkdir -p $(DATAX_DIR)
	@set -eu; \
	repo_root=$$(pwd); \
	version=$$(cd $(DATAX_REPO_DIR) && git describe --tags --always --dirty 2>/dev/null || echo unknown); \
	build_time=$$(date '+%Y-%m-%d %H:%M:%S'); \
	commit_id=$$(cd $(DATAX_REPO_DIR) && git rev-parse --short HEAD 2>/dev/null || echo unknown); \
	for platform in $(DATAX_PLATFORMS); do \
		os=$${platform%-*}; arch=$${platform#*-}; \
		printf '  -> %s/%s\n' "$$os" "$$arch"; \
		(cd $(DATAX_REPO_DIR) && GOOS="$$os" GOARCH="$$arch" go build \
			-ldflags "-X 'main.Version=$$version' -X 'main.BuildTime=$$build_time' -X 'main.CommitID=$$commit_id'" \
			-o "$$repo_root/$(DATAX_DIR)/datax-$$platform" .); \
	done
	@chmod +x $(DATAX_DIR)/datax-*
	@echo -e "$(GREEN)DataX 构建完成: $(DATAX_DIR)/datax-*$(NC)"

# 清理本地 DataX 构建产物
.PHONY: datax-clean
datax-clean:
	@echo -e "$(YELLOW)清理 DataX 构建产物...$(NC)"
	rm -rf $(DATAX_DIR)
	@echo -e "$(GREEN)清理完成$(NC)"

# 构建后端 (AMD平台)
.PHONY: build
build: $(DIST_DIR)
	@echo -e "$(YELLOW)构建前端...$(NC)"
	cd $(FRONTEND_DIR) && pnpm install && pnpm run build;
	@echo -e "$(GREEN)前端构建完成$(NC)"
	@echo -e "$(YELLOW)构建 Linux AMD64...$(NC)"
	cd $(MAIN_PACKAGE) && GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 .
	@echo -e "$(GREEN)构建完成: $(DIST_DIR)/$(BINARY_NAME)-linux-amd64$(NC)"

# 构建 (ARM64)
.PHONY: build-arm64
build-arm64: $(DIST_DIR)
	@echo -e "$(YELLOW)构建前端...$(NC)"
	cd $(FRONTEND_DIR) && pnpm install && pnpm run build;
	@echo -e "$(GREEN)前端构建完成$(NC)"
	@echo -e "$(YELLOW)构建 Linux ARM64...$(NC)"
	cd $(MAIN_PACKAGE) && GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 .
	@echo -e "$(GREEN)构建完成: $(DIST_DIR)/$(BINARY_NAME)-linux-arm64$(NC)"


# 构建 Docker 镜像 (AMD64)
.PHONY: docker
docker: build
	@if [ ! -x "$(DATAX_DIR)/datax-linux-amd64" ]; then $(MAKE) datax; fi
	@echo -e "$(YELLOW)构建 Docker 镜像 $(DOCKER_IMAGE):$(VERSION)-amd64...$(NC)"
	docker build --platform linux/amd64 -f docker/Dockerfile \
		--build-arg BINARY_NAME=$(BINARY_NAME) \
		--build-arg BINARY_VERSION=linux-amd64 \
		--build-arg DATAX_VERSION=linux-amd64 \
		--build-arg CONFIG_FILE=$(CONFIG_FILE) \
		-t $(DOCKER_IMAGE):$(VERSION)-amd64 .
	@echo -e "$(GREEN)Docker 镜像构建完成: $(DOCKER_IMAGE):$(VERSION)-amd64$(NC)"
	mkdir -p $(DIST_DIR)
	docker save $(DOCKER_IMAGE):$(VERSION)-amd64 > $(DIST_DIR)/$(DOCKER_IMAGE)-$(VERSION)-amd64.tar
	@echo -e "$(GREEN)Docker 镜像保存完成: $(DIST_DIR)/$(DOCKER_IMAGE)-$(VERSION)-amd64.tar$(NC)"

# 构建 Docker 镜像 (ARM64)
.PHONY: docker-arm64
docker-arm64: build-arm64
	@if [ ! -x "$(DATAX_DIR)/datax-linux-arm64" ]; then $(MAKE) datax; fi
	@echo -e "$(YELLOW)构建 ARM64 Docker 镜像 $(DOCKER_IMAGE):$(VERSION)-arm64...$(NC)"
	docker build --platform linux/arm64 -f docker/Dockerfile \
		--build-arg BINARY_NAME=$(BINARY_NAME) \
		--build-arg BINARY_VERSION=linux-arm64 \
		--build-arg DATAX_VERSION=linux-arm64 \
		--build-arg CONFIG_FILE=$(CONFIG_FILE) \
		-t $(DOCKER_IMAGE):$(VERSION)-arm64 .
	@echo -e "$(GREEN)ARM64 Docker 镜像构建完成: $(DOCKER_IMAGE):$(VERSION)-arm64$(NC)"
	@echo "如需运行，请执行: make docker-run-arm64 VERSION=$(VERSION)"


# docker 启动 amd64
.PHONY: docker-run
docker-run:
	docker run -d \
		--name datax-admin \
		-p 28080:80 \
		-v $(CURDIR)/logs:/app/logs \
		-v $(CURDIR)/data:/app/data \
		$(DOCKER_IMAGE):$(VERSION)-amd64

# docker 启动 arm64
.PHONY: docker-run-arm64
docker-run-arm64:
	docker run -d \
		--name datax-admin \
		-p 28080:80 \
		-v $(CURDIR)/logs:/app/logs \
		-v $(CURDIR)/data:/app/data \
		$(DOCKER_IMAGE):$(VERSION)-arm64

# 构建所有架构的 Docker 镜像
.PHONY: docker-all
docker-all: docker docker-arm64
	@echo -e "$(GREEN)所有架构的 Docker 镜像构建完成$(NC)"

# 推送多架构 Docker 镜像并创建 latest 标签
.PHONY: docker-push
docker-push: docker-all
	@echo -e "$(YELLOW)推送多架构 Docker 镜像并创建 latest 标签...$(NC)"
	@echo -e "$(YELLOW)使用 Docker Hub 用户名: $(DOCKER_USERNAME)$(NC)"

	# 为镜像添加标签
	docker tag $(DOCKER_IMAGE):$(VERSION)-amd64 $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-amd64
	docker tag $(DOCKER_IMAGE):$(VERSION)-arm64 $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-arm64

	# 推送镜像到 Docker Hub
	docker push $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-amd64
	docker push $(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-arm64

	# 删除现有的 latest 标签
	@echo -e "$(YELLOW)删除现有的 latest 标签...$(NC)"
	docker manifest rm $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest || true

	# 创建并推送多架构清单
	docker manifest create $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest --amend\
		$(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-amd64 \
		$(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-arm64

	# 为清单中的每个镜像添加架构信息
	docker manifest annotate $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest \
		$(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-amd64 --os linux --arch amd64
	docker manifest annotate $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest \
		$(DOCKER_USERNAME)/$(DOCKER_IMAGE):$(VERSION)-arm64 --os linux --arch arm64

	# 推送清单
	docker manifest push $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest

	@echo -e "$(GREEN)多架构 Docker 镜像推送完成$(NC)"
	@echo -e "$(GREEN)镜像可通过以下方式拉取:$(NC)"
	@echo "  docker pull $(DOCKER_USERNAME)/$(DOCKER_IMAGE):latest"
