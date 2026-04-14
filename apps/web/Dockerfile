# ===================================================================
# Neo Key 前端 Docker 镜像构建文件（多阶段构建）
# ===================================================================
#
# 什么是 Docker 镜像？
#   镜像 = 一个"打包好的运行环境"，包含代码、依赖、配置，可以在任何装了 Docker 的机器上运行。
#
# 什么是多阶段构建？
#   把"构建"和"运行"分成两个阶段：
#     Stage 1 (builder): 安装所有依赖 + 编译 Next.js → 体积大（~1GB+）
#     Stage 2 (runner):  只复制编译产物，丢弃源码和开发依赖 → 体积小（~150MB）
#   好处：最终镜像非常精简，减少安全攻击面和传输时间。
#
# ===================================================================

# ── Stage 1: 构建阶段 ──

# FROM: 指定基础镜像
#   node:22-alpine = 带 Node.js 22 的 Alpine Linux（一个极精简的 Linux 发行版，~5MB）
#   AS builder = 给这个阶段取名叫 "builder"，后面可以用 --from=builder 引用它的产物
FROM node:22-alpine AS builder

# corepack 是 Node.js 内置的包管理器管理工具
# 启用它才能使用 pnpm（本项目使用 pnpm 管理依赖）
RUN corepack enable

# WORKDIR: 设置容器内的工作目录（类似 cd，不存在会自动创建）
# 后续所有命令都在 /app 目录下执行
WORKDIR /app

# ── 依赖安装（利用 Docker 层缓存优化构建速度）──
#
# Docker 的核心优化机制："层缓存"
#   Docker 构建镜像时，每条指令生成一个"层"。如果某一层的输入文件没变，
#   Docker 会直接复用缓存，跳过执行。
#
# 策略：先只复制依赖声明文件 → 安装依赖 → 再复制源码
#   这样当你只改了业务代码（没改依赖），Docker 会跳过耗时的 pnpm install，
#   直接从"复制源码"这一步开始，大幅加速构建。

# 复制前端依赖声明文件
WORKDIR /app/apps/web
COPY apps/web/package.json apps/web/pnpm-lock.yaml ./

# --frozen-lockfile: 严格按锁文件安装，保证所有环境的依赖版本完全一致
RUN pnpm install --frozen-lockfile

# ── 源码复制与构建 ──

# 现在复制实际源码（这一步会在代码变更时重新执行，但依赖层已缓存）
COPY apps/web/ ./

# 构建前端静态导出产物
# 构建产物在 out/ 目录下
RUN pnpm run build


# ── Stage 2: 运行阶段 ──

# 从一个全新的基础镜像开始（不继承 Stage 1 的源码和 node_modules）
FROM node:22-alpine AS runner
WORKDIR /app

# 告诉 Node.js 以生产模式运行（禁用开发调试功能，优化性能）
ENV NODE_ENV=production

# 安全最佳实践：创建非 root 用户
# 生产环境永远不要以 root 运行应用，防止容器逃逸时获得宿主机 root 权限
RUN addgroup --system --gid 1001 nodejs \
 && adduser --system --uid 1001 nextjs

# --from=builder: 从 Stage 1 的构建产物中复制文件（不是从宿主机）
#
# 生产环境只保留静态导出产物和一个极小的 Node 代理服务器
# 代理服务器负责：
#   1. 提供 out/ 下的静态文件
#   2. 将 /api/* 代理到后端服务
#
# 需要复制三部分：
#   1. out/         - Next.js 静态导出结果
#   2. serve-export - 运行时静态服务器 + /api 反向代理
#   3. entrypoint   - 从 YAML 中提取运行参数后启动 Node 服务
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/out ./out
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/scripts/serve-export.mjs /app/scripts/serve-export.mjs
COPY --chown=nextjs:nodejs apps/web/scripts/docker-entrypoint.sh /app/docker-entrypoint.sh

# 切换到非 root 用户
USER nextjs

# EXPOSE: 声明容器内应用监听的端口（仅作文档用途，实际端口映射由 docker run -p 控制）
EXPOSE 3000

# 设置默认配置文件位置
ENV ORION_KEY_CONFIG=/app/config/app.yaml HOSTNAME="0.0.0.0"

# CMD: 容器启动时执行的命令
# 先从 YAML 配置中读取 web.port / web.backend_url，再运行静态服务
RUN chmod +x /app/docker-entrypoint.sh
CMD ["/app/docker-entrypoint.sh"]
