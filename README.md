# DataX Admin



![image](https://github.com/user-attachments/assets/8a07b6e3-7c47-4f23-9fd9-ff7c7d802787)

DataX Admin 是一个基于 Go 和 Vue.js 构建的现代化数据同步任务管理平台，提供了友好的界面来配置和管理 DataX 数据同步任务。

## 功能特性

### 核心功能
- 🎯 **可视化配置 DataX 任务** - 支持多种数据源的可视化配置
- 📊 **实时监控任务执行状态** - 任务执行状态实时监控和历史记录
- 🗄️ **多数据源支持** - 支持 MySQL、PostgreSQL、Oracle 等
- ⏰ **任务调度和定时执行** - 基于 Cron 表达式的灵活任务调度
- 🔐 **完整的权限管理系统** - 基于角色的权限控制，支持菜单和按钮级别权限
- 🖥️ **终端管理** - SSH 终端连接管理，支持密码和密钥文件认证
- 📈 **系统监控和性能分析** - 实时系统资源监控和性能分析
- 🐳 **容器化部署** - 支持多架构部署（AMD64/ARM64）

### 技术特性
- 🎨 **现代化 UI** - 基于 shadcn-vue + Reka UI + Tailwind CSS v4 的现代化界面
- 🔒 **安全认证** - 基于 Cookie 的会话认证与 RBAC 权限；传输机密性请依赖 HTTPS（前端内置加密仅为混淆，不提供机密性）
- 🚀 **热重载开发** - 开发环境支持前后端热重载
- 📱 **响应式设计** - 适配各种屏幕尺寸
- 🔧 **环境变量配置** - 支持 Docker 环境变量配置

## 系统要求

- Go 1.27.4 或更高版本（go.mod 已声明 `go 1.27.4`，低于该版本会由 Go 自动下载工具链）
- Node.js 22 或更高版本 + pnpm
- 数据库（三选一）：
  - MySQL 8.0 或更高版本
  - PostgreSQL 12 或更高版本
  - GaussDB（兼容 PostgreSQL 协议）
- DataX 环境

## 快速开始

### 使用 Docker（推荐）

1. 拉取镜像
```bash
docker pull lisongyu/datax-admin:latest
```

2. 准备持久化目录（容器内应用与 nginx 以 uid/gid 10001 运行）
```bash
mkdir -p logs data
chown -R 10001:10001 logs data
```

3. 运行容器

**使用 MySQL 数据库：**
```bash
docker run -d \
  --name datax-admin \
  -p 28080:80 \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/data:/app/data \
  -e DB_TYPE=mysql \
  -e DB_HOST=host.docker.internal \
  -e DB_PORT=3306 \
  -e DB_USERNAME=root \
  -e DB_PASSWORD=your_password \
  -e DB_DBNAME=datax_admin \
  -e AUTH_SECRET="$(openssl rand -base64 48)" \
  lisongyu/datax-admin:latest
```

**使用 PostgreSQL / GaussDB 数据库：**
```bash
docker run -d \
  --name datax-admin \
  -p 28080:80 \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/data:/app/data \
  -e DB_TYPE=postgres \
  -e DB_HOST=host.docker.internal \
  -e DB_PORT=5432 \
  -e DB_USERNAME=postgres \
  -e DB_PASSWORD=your_password \
  -e DB_DBNAME=datax_admin \
  -e DB_SCHEMA=public \
  -e DB_SSL_MODE=disable \
  -e DB_TIME_ZONE=Asia/Shanghai \
  -e AUTH_SECRET="$(openssl rand -base64 48)" \
  lisongyu/datax-admin:latest
```

> 说明：Linux 宿主机如未启用 `host.docker.internal`，请将 `DB_HOST` 替换为数据库实际可达 IP/域名，或在 `docker run` 中添加 `--add-host=host.docker.internal:host-gateway`。通过纯 HTTP（非 HTTPS）访问非 localhost 地址时，请额外设置 `-e AUTH_COOKIE_SECURE=false`。

**环境变量说明：**
- `DB_TYPE`: 数据库类型（默认：mysql，支持：mysql, postgres, gaussdb）
- `DB_HOST`: 数据库主机地址（默认：host.docker.internal）
- `DB_PORT`: 数据库端口（MySQL默认：3306，PostgreSQL默认：5432）
- `DB_USERNAME`: 数据库用户名（默认：root）
- `DB_PASSWORD`: 数据库密码（必须设置）
- `DB_DBNAME`: 数据库名称（默认：datax_admin；同时兼容别名 `DB_NAME`）
- `DB_SCHEMA`: PostgreSQL / GaussDB Schema（默认：public）
- `DB_SSL_MODE`: PostgreSQL / GaussDB SSL模式（默认：disable）
- `DB_TIME_ZONE`: 数据库时区（默认：Asia/Shanghai）
- `AUTH_SECRET`: Session 签名密钥（>=32 字节随机字符串，建议用 `openssl rand -base64 48` 生成；未设置时每次启动随机生成，重启后所有会话失效）
- `AUTH_COOKIE_SECURE`: 是否仅通过 HTTPS 发送会话 Cookie（默认：true；纯 HTTP 测试可设为 false）
- `INIT_FORCE_RESET`: 初始化强制重置（默认：false） // 清空并重新初始化用户、角色和权限数据
- `INIT_DEFAULT_PASSWORD`: 默认管理员用户密码（首次初始化或 force_reset=true 时生效；留空则随机生成并写入 `data/initial_admin_password.txt`，不会打印到日志）

**注意：** 请确保数据库已创建并可访问，系统会自动创建所需的表结构。

### 数据库初始化

系统支持 **MySQL**、**PostgreSQL** 和 **GaussDB** 数据库，在运行系统之前，请确保：

#### MySQL 数据库
1. MySQL 数据库服务已启动
2. 创建数据库（如果不存在）：
```sql
CREATE DATABASE datax_admin CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
```
3. 确保数据库用户有足够的权限访问该数据库
4. 在 `config.yaml` 中设置 `db.type: mysql`

#### PostgreSQL 数据库
1. PostgreSQL 数据库服务已启动
2. 创建数据库（如果不存在）：
```sql
CREATE DATABASE datax_admin;
```
3. 确保数据库用户有足够的权限访问该数据库
4. 在 `config.yaml` 中设置 `db.type: postgres`
5. 可参考 `config-postgres.yaml` 配置示例

系统首次启动时会自动创建所需的表结构和初始数据。

#### 强制重新初始化

如果需要重新初始化数据（会清空现有数据），可以在配置文件中设置：

```yaml
init:
  force_reset: true
```

**⚠️ 警告：** 此操作会删除所有现有的用户、角色和权限数据，请谨慎使用！完成后请立即将 `force_reset` 改回 `false`。
也可使用独立重置工具 [`tools/reset_data.go`](tools/README.md) 交互式重置。

访问 http://localhost:28080/datax/ 即可使用系统。

### 从源码构建

1. 克隆仓库
```bash
git clone https://github.com/lisyfun/datax-admin.git
cd datax-admin
```

2. 使用 Makefile 构建（推荐）
```bash
# 完整构建（前端 + 后端 + AMD64 Docker 镜像；默认内置 config-mysql.yaml 模板）
make docker VERSION=v1.0.0
```

> DataX 通过 Git submodule 引入，二进制不再提交到仓库。首次克隆请使用
> `git clone --recurse-submodules`；`make docker` / `make docker-arm64` 会在需要时
> 自动执行 `make datax`，从 `third_party/go-datax` 本地编译对应平台二进制。

3. 运行容器
```bash
docker run -d \
  --name datax-admin \
  -p 28080:80 \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/data:/app/data \
  -e DB_HOST=host.docker.internal \
  -e DB_PORT=3306 \
  -e DB_USERNAME=root \
  -e DB_PASSWORD=your_password \
  -e DB_DBNAME=datax_admin \
  -e AUTH_SECRET="$(openssl rand -base64 48)" \
  datax-admin:v1.0.0-amd64
```


## 开发和构建

项目提供了完整的 Makefile 来简化开发和构建过程。

### 开发环境

**启动开发服务（推荐）**
```bash
make run
```
此命令会同时启动前端和后端服务，支持热重载：
- 后端服务：http://localhost:28080
- 前端服务：http://localhost:3000

### 构建命令

- `make build` - 构建前端和后端（Linux AMD64）
- `make build-arm64` - 构建前端和后端（Linux ARM64）
- `make build-frontend` - 仅构建前端
- `make submodule` - 初始化/更新 DataX submodule
- `make datax` - 从 submodule 构建 DataX（darwin-arm64 / linux-amd64 / linux-arm64）
- `make datax-clean` - 清理本地 DataX 构建产物
- `make docker VERSION=v1.0.0` - 构建 Docker 镜像（AMD64）
- `make docker-arm64 VERSION=v1.0.0` - 构建 Docker 镜像（ARM64）
- `make docker-all VERSION=v1.0.0` - 构建所有架构的 Docker 镜像
- `make clean` - 清理构建产物
- `make help` - 显示帮助信息

### DataX 依赖

go-datax 以 Git submodule 的形式放在 `third_party/go-datax`，源码不进入 datax-admin 主仓库；
DataX 二进制在构建时从 submodule 本地编译，也不提交到仓库。

```bash
# 克隆主仓库时一并拉取 submodule
git clone --recurse-submodules https://github.com/lisyfun/datax-admin.git

# 已有仓库初始化 submodule
git submodule update --init --recursive

# 更新到 go-datax main 分支最新提交
git submodule update --remote third_party/go-datax

# 构建三平台 DataX 二进制
make datax

# 清理本地产物
make datax-clean
```

- submodule 路径：`third_party/go-datax`（`.gitmodules` 中 `branch = main`）
- 产物：`datax/datax-darwin-arm64`、`datax/datax-linux-amd64`、`datax/datax-linux-arm64`
- `datax/` 已在 `.gitignore` 中忽略，不会提交
- 运行时仍以独立进程执行 DataX，保留进程隔离
- 本地开发：把 `config.yaml` 的 `datax.bin` 指向 `./datax/datax-darwin-arm64`（或对应平台文件）
- 更新流程：先在 go-datax 提交并推送，再在主仓库执行 `git submodule update --remote third_party/go-datax`，提交新的 submodule 指针


## 配置说明

### 环境变量配置（Docker 推荐）

使用 Docker 运行时，可以通过环境变量进行配置：

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `DB_TYPE` | 数据库类型（mysql / postgres / gaussdb） | mysql |
| `DB_HOST` | 数据库主机地址 | host.docker.internal |
| `DB_PORT` | 数据库端口 | 3306 (MySQL) / 5432 (PostgreSQL) |
| `DB_USERNAME` | 数据库用户名 | root |
| `DB_PASSWORD` | 数据库密码 | 无（必须设置） |
| `DB_DBNAME` | 数据库名称（同时兼容别名 `DB_NAME`） | datax_admin |
| `DB_SCHEMA` | PostgreSQL / GaussDB Schema | public |
| `DB_SSL_MODE` | PostgreSQL / GaussDB SSL模式 | disable |
| `DB_TIME_ZONE` | 数据库时区 | Asia/Shanghai |
| `AUTH_SECRET` | Session 签名密钥（>=32 字节，建议 `openssl rand -base64 48`；不足 32 字节拒绝启动） | 空（每次启动随机生成，重启后会话失效） |
| `AUTH_ALLOW_REGISTER` | 是否开放公开注册 | false |
| `AUTH_COOKIE_SECURE` | 是否仅通过 HTTPS 发送会话 Cookie | true |
| `SECURITY_ENCRYPTION_KEY` | 凭据加密密钥（SSH/Kafka/Redis） | 空（自动生成 `data/encryption.key`） |
| `INIT_FORCE_RESET` | 是否强制清空并重置默认用户/角色/权限 | false |
| `INIT_DEFAULT_PASSWORD` | 首次初始化时 admin 的密码 | 空（随机生成并写入 `data/initial_admin_password.txt`，权限 0600） |
| `SERVER_PORT` | 服务端口 | :28080 |
| `SERVER_LISTEN_ADDR` | 实际监听地址（生产环境建议 `127.0.0.1:28080`） | 空（使用 SERVER_PORT） |
| `DATAX_HOME` | DataX 安装目录 | /app |
| `DATAX_BIN` | DataX 可执行文件路径 | /app/bin/datax |

### 配置文件（源码部署）

系统配置文件位于 `config.yaml`：

```yaml
server:
  port: ":28080"
  mode: release
  base_path: "/"
  listen_addr: ""     # 为空使用 port；生产环境建议 "127.0.0.1:28080"，仅由 nginx 反向代理访问
  max_file_size: 100  # 单个上传文件上限（MB），同时限制整个 multipart 请求体
  max_json_body_mb: 16
  read_header_timeout: 10   # 秒
  read_timeout: 1800        # 秒；与 nginx 上传超时一致，0=不限制
  write_timeout: 1800       # 秒；0=不限制（大文件下载）
  idle_timeout: 120         # 秒
  allowed_origins: []       # 默认不放开跨域；确有需要时填写具体来源
  cors_allow_credentials: false
  # 可信反向代理 IP/CIDR；经 nginx 等代理部署时填入代理地址，留空则不信任任何代理
  trusted_proxies:
    - "127.0.0.1"
    - "::1"

db:
  type: mysql  # 数据库类型: mysql, postgres
  host: localhost
  port: 3306   # MySQL: 3306, PostgreSQL: 5432
  username: root
  password: your_password
  dbname: datax_admin
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600
  log_mode: warn
  charset: utf8mb4        # MySQL专用
  time_zone: Asia/Shanghai
  ssl_mode: disable       # PostgreSQL专用

datax:
  home: "/app"  # DataX 安装目录
  bin: "/app/bin/datax"  # DataX 可执行文件路径

# 认证配置
auth:
  # >=32 字节随机密钥，建议 `openssl rand -base64 48`；不足 32 字节将拒绝启动。
  # 为空时每次启动随机生成，重启后所有会话失效（会导致全员掉线）。
  secret: ""
  expiration: 86400                 # 过期时间(秒)，86400=1天
  allow_register: false             # 是否允许公开注册（生产环境保持 false）
  cookie_secure: true               # 生产环境必须为 true；本地 http://localhost 开发可设为 false
  # 登录失败锁定，默认关闭（避免账号锁定 DoS）；进程内计数，多实例部署无效
  login_limit:
    enabled: false
    max_attempts: 5
    max_attempts_per_user: 20
    max_attempts_per_ip: 50
    window_seconds: 900

# 敏感数据加密（SSH/Kafka/Redis 凭据）
# 为空时自动生成 data/encryption.key，请持久化该文件；丢失后已有凭据无法解密
security:
  encryption_key: ""

# SSH 主机密钥校验
ssh:
  known_hosts_path: "data/known_hosts"  # 请持久化 data 目录（容器挂载 /app/data）
  insecure_ignore_host_key: false       # 仅测试环境可设为 true
  strict_host_key_checking: true        # 默认严格：拒绝未知主机
  trust_on_first_use: false             # 显式开启后首次连接记录主机密钥（TOFU）

# Kafka 客户端 TLS 校验（SASL_SSL 连接）
kafka:
  insecure_skip_verify: false       # 仅测试环境可设为 true；默认校验证书与主机名
  ca_file: ""                       # 自签 CA 证书路径（PEM）

logger:
  log_path: "logs"  # 日志文件路径
  max_size: 100     # 单个日志文件最大大小（MB）
  max_backups: 7    # 最大保留的旧日志文件数
  max_age: 30       # 日志文件保留的最大天数
  compress: true    # 是否压缩旧日志文件

# 初始化配置
init:
  force_reset: false        # 是否强制重新初始化数据（会清空现有数据）
  default_password: ""      # 为空时随机生成并写入 password_file（不会打印到日志）
  password_file: "data/initial_admin_password.txt"  # 权限 0600，登录后请删除

# 任务安全配置
job:
  # Shell 任务安全策略已改为数据库动态管理（表 shell_security_policies），
  # 采用 mvdan.cc/sh/v3 进行 Bash/Sh AST 语法树校验（支持命令白/黑名单、解释器、工作目录前缀、
  # 禁止命令替换/管道/重定向与脚本长度限制）。管理员请在前端「任务管理 → Shell 安全策略」中配置。
  # 此处的 job.shell 仅在数据库尚无策略记录时作为首次初始化的种子回退值，后续以数据库策略为准。
  shell:
    enabled: false
    allowed_commands: []
```

> Shell 任务安全策略：所有 Shell 任务在创建、更新、启动及执行前均会经过基于 `mvdan.cc/sh/v3` 的 AST 安全策略校验（默认关闭且内置高危命令黑名单，拦截动态命令名与命令替换绕过）。管理员可在界面「任务管理 → Shell 安全策略」实时调整策略并在线预检脚本，无需重启服务或修改 YAML；YAML 中的 `job.shell` 仅用于数据库首次无策略记录时的初始种子回退。

> 会话吊销：修改密码、重置密码或登出后，服务端会递增用户的会话版本号，
> 此前签发的会话 Cookie 立即失效（包括被窃取的 Cookie）。升级到本版本后，
> 旧版本签发的会话不包含版本号，需要重新登录一次。

> 前端应用层加密（`VITE_ENABLE_ENCRYPTION`）默认关闭。它把对称密钥打包进前端 JS，
> 任何访问者都能取到，不提供机密性；传输安全请依赖 HTTPS。

> 外部页面嵌入：`/external-iframe` 只允许 `VITE_IFRAME_ALLOWED_ORIGINS` 白名单内的来源，
> 默认全部拒绝。若通过 Docker/nginx 部署，还需要在 `docker/nginx.conf` 的 CSP 中把
> `frame-src` 配置为对应来源（当前 CSP 为 `default-src 'self'`，会阻止所有外部 iframe）。

### 安全模型与租户隔离

本系统当前按**单租户、共享工作区**设计：权限是功能级 RBAC（如「能否管理 Redis」），
不包含对象级归属校验。拥有某类功能权限的用户可以查看/操作该类的全部对象
（任务、终端、Kafka 集群、Redis 连接等）。详细风险与多租户改造方案见
[`docs/security-model.md`](docs/security-model.md)。

> 非 root 运行：镜像内应用与 nginx 均以 uid/gid 10001 运行。绑定挂载 `./logs`、`./data`
> 等目录时，请先执行 `chown -R 10001:10001 logs data`，否则会因权限不足无法写入。
> 建议同时挂载 `./data` 以持久化 `encryption.key`、`known_hosts` 与初始口令文件。

> 升级提示：旧版本把 SSH/Kafka/Redis 凭据以明文写入数据库。升级后这些历史数据仍可正常读取，
> 首次保存时会自动转为加密存储。请务必持久化 `data/encryption.key`（或固定
> `SECURITY_ENCRYPTION_KEY`），否则重建容器后无法解密已有凭据。

> SSH 主机密钥升级提示：默认改为严格模式并拒绝未知主机，known_hosts 默认路径也从
> `~/.ssh/known_hosts` 改为 `data/known_hosts`。升级后首次连接已有主机会失败，
> 可先导入原有 known_hosts 到新路径，或在确认安全的前提下临时设置
> `ssh.trust_on_first_use=true` 记录一次主机密钥。请持久化 `data` 目录，否则容器重建后需重新信任。

## 项目结构

```
datax-admin/
├── web/                     # 前端项目目录 (Vue 3 + TypeScript + shadcn-vue + Tailwind CSS v4)
│   ├── src/
│   │   ├── api/            # API 接口定义
│   │   ├── assets/         # 静态资源
│   │   ├── components/     # 公共组件
│   │   ├── directives/     # 自定义指令（权限指令等）
│   │   ├── layouts/        # 布局组件
│   │   ├── router/         # 路由配置
│   │   ├── stores/         # 状态管理 (Pinia)
│   │   ├── styles/         # 全局样式
│   │   ├── types/          # TypeScript 类型定义
│   │   ├── utils/          # 工具函数
│   │   └── views/          # 页面组件
│   │       ├── dashboard/  # 仪表盘
│   │       ├── job/        # 任务管理
│   │       ├── terminal/   # 终端管理
│   │       ├── system/     # 系统管理
│   │       └── login/      # 登录页面
│   ├── package.json
│   ├── vite.config.ts
│   └── index.html
│
├── config/                 # 配置管理
├── controllers/            # 控制器层
├── datax/                  # 构建时编译的 DataX 二进制（不纳入 Git）
├── third_party/
│   └── go-datax/           # DataX 源码 Git submodule
├── docker/                 # Docker 配置文件
├── middleware/             # 中间件（认证、安全、日志等）
├── models/                 # 数据模型 (GORM)
├── routes/                 # 路由配置
├── services/               # 业务逻辑层
├── types/                  # Go 类型定义
├── utils/                  # 工具函数
├── bin/                    # 编译后的可执行文件
├── logs/                   # 日志文件目录
├── Makefile               # 构建脚本
├── go.mod                 # Go 模块文件
├── go.sum                 # Go 模块校验文件
├── main.go                # 主入口文件
└── config.yaml            # 配置文件
```

## 开发指南

### 技术栈

**前端技术栈：**
- Vue 3 + TypeScript
- shadcn-vue + Reka UI + Tailwind CSS v4（UI 组件与样式）
- Vite（构建工具）
- Pinia（状态管理）
- Vue Router（路由管理）
- Axios（HTTP 客户端）

**后端技术栈：**
- Go 1.27.4+
- Gin（Web 框架）
- GORM（ORM 框架）
- MySQL / PostgreSQL / GaussDB（数据库）
- Cron（任务调度）

### 开发环境设置

1. **克隆项目**
```bash
git clone https://github.com/lisyfun/datax-admin.git
cd datax-admin
```

2. **启动开发服务**
```bash
make run
```

3. **访问应用**
- 前端开发服务：http://localhost:3000/datax/
- 后端 API 服务：http://localhost:28080

### 代码规范

- 前端遵循 Vue 3 + TypeScript 开发规范
- 后端遵循 Go 语言规范
- 使用 ESLint 和 Prettier 进行代码格式化
- 使用 golangci-lint 进行 Go 代码检查

### 主要功能模块

- **仪表盘**：系统概览、统计信息、系统监控
- **任务管理**：DataX 任务的创建、编辑、执行、监控
- **终端管理**：SSH 终端连接管理，支持密码和密钥认证
- **系统管理**：用户管理、角色管理、权限管理
- **权限系统**：基于角色的访问控制，支持菜单和按钮级别权限


## 贡献指南

1. Fork 本仓库
2. 创建功能分支
3. 提交代码
4. 创建 Pull Request

## 许可证

[MIT License](LICENSE)
