<div align="center">

# Neo Key

**自动化数字商品（卡密）发卡平台**

简体中文 | [English](README.en.md)

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-1.12-009688)
![GORM](https://img.shields.io/badge/GORM-1.31-4455ff)
![Next.js](https://img.shields.io/badge/Next.js-16-black?logo=next.js)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14+-336791?logo=postgresql&logoColor=white)
![pnpm](https://img.shields.io/badge/pnpm-9+-f69220?logo=pnpm&logoColor=white)

</div>

## 当前状态

本仓库已经以 `apps/api-go` 作为唯一后端实现，原 Java / Spring Boot 版本已从工作区移除。

本次检查结果：

- Java 控制器暴露的 `74` 个接口，Go 路由层已实现 `74` 个。
- Java 实体层 `19` 个模型，Go 侧对应 `19` 个结构体。
- 维护模式、JWT、限流、Turnstile、Webhook 白名单、初始化种子数据、上传校验等基础能力在 Go 版本中均有对应实现。

## 目录结构

```text
neo-key/
├── apps/
│   ├── api-go/              # Go 后端（Gin + GORM）
│   │   └── Dockerfile       # API 单镜像构建
│   └── web/                 # Next.js 前端
│       ├── Dockerfile       # Web 容器构建
│       └── scripts/         # 前端开发 / 部署脚本
├── config/
│   └── app.yaml             # 统一 YAML 配置文件（带中文注释）
├── docker/
│   └── compose.prod.yml     # 生产环境编排
└── scripts/
    └── package.ps1          # 一键打包脚本
```

## 核心特性

- 自动发卡：订单支付后自动分配卡密并支持邮件通知
- 多支付渠道：易支付、USDT(BEP/TRC) 等可扩展支付方式
- 管理后台：商品、分类、卡密、订单、用户、风控、站点配置
- 游客与会员：支持游客购物车、登录后自动合并购物车
- 风控能力：IP 限流、设备指纹限流、登录锁定、维护模式、Turnstile
- 审核链路：TXID 提交、人工审核、异常订单追踪

## 统一配置

项目配置已统一迁移到 [config/app.yaml](config/app.yaml)。

特点：

- 所有核心应用配置集中到一份 YAML
- 配置文件内已写好中文注释
- Go 后端默认会自动查找 `config/app.yaml`
- Docker 部署会把同一份 YAML 挂载到 `api` / `web` 容器

关键配置段：

```yaml
server:
  port: "8083"
  context_path: "/api"

web:
  enabled: true
  port: "3000"
  backend_url: "http://127.0.0.1:8083"

database:
  url: "jdbc:postgresql://localhost:5432/db"
  username: "postgres"
  password: "postgres"
```

## 本地开发

### 1. 准备配置

直接编辑 [config/app.yaml](config/app.yaml)。

### 2. 启动后端

```bash
cd apps/api-go
go run ./cmd/server
```

默认监听：`http://localhost:8083/api`

如需初始化演示数据，可执行：

```bash
cd apps/api-go
go run ./cmd/seed
```

### 3. 启动前端

```bash
cd apps/web
pnpm install
pnpm dev
```

默认访问：`http://localhost:3000`

前端开发模式下已通过 `next.config.mjs` 把 `/api/*` 代理到 `http://localhost:8083`。

## Docker 部署

### 1. 准备文件

```bash
cp .env.example .env
```

然后修改：

- `config/app.yaml`：应用配置
- `.env`：镜像标签与 BEPUSDT 第三方服务变量

### 2. 启动

```bash
docker compose -f docker/compose.prod.yml up -d
```

说明：

- `api` / `web` 都会挂载同一份 `config/app.yaml`
- `uploads/` 目录会持久化上传文件
- `bepusdt` 由于上游镜像限制，仍使用环境变量配置

## 一键打包

执行：

```powershell
pwsh -File ./scripts/package.ps1
```

默认输出目录：

```text
dist/release/neo-key-windows-amd64/
```

产物内容：

- `api/`：Go 后端可执行文件（已内嵌前端静态资源）
- `config/`：YAML 配置
- `uploads/`：上传目录
- `start.ps1` / `start.sh`：启动脚本

## 前端发布方式

当前前端已经使用静态导出构建：

- 开发阶段：`apps/web` 通过 Next.js dev server 运行
- Docker 阶段：`apps/web/Dockerfile` 产出独立 Web 容器，负责静态文件服务和 `/api` 代理
- 一键打包阶段：前端导出产物会同步到 Go embed 目录，并打进后端二进制

## 构建校验

本次已实际通过：

- `go mod tidy`
- `go build ./...`（`apps/api-go`）
- `pnpm build:embed`（`apps/web`）
- `pwsh -File ./scripts/package.ps1 -SkipInstall`

## License

[MIT](LICENSE) © 2026 Pizixi
