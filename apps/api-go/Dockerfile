# ===================================================================
# Neo Key 单镜像构建文件
# - 前端导出为静态文件
# - 静态文件通过 Go embed 打进后端二进制
# ===================================================================

FROM node:22-alpine AS web-builder

RUN corepack enable

WORKDIR /src/apps/web

COPY apps/web/package.json apps/web/pnpm-lock.yaml ./

RUN pnpm install --frozen-lockfile

COPY apps/web/ ./

RUN pnpm run build

FROM golang:1.25-alpine AS builder

WORKDIR /src/apps/api-go

COPY apps/api-go/go.mod apps/api-go/go.sum ./
RUN go mod download

COPY apps/api-go/ ./
COPY --from=web-builder /src/apps/web/out ./internal/http/frontend/dist

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/neo-key-api ./cmd/server

FROM alpine:3.21 AS runner

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S orion \
 && adduser -S -G orion orion \
 && mkdir -p /app/config /app/uploads \
 && chown -R orion:orion /app

COPY --from=builder /out/neo-key-api /app/neo-key-api

USER orion

ENV ORION_KEY_CONFIG=/app/config/app.yaml

EXPOSE 8083

CMD ["/app/neo-key-api"]
