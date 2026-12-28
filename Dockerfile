# 单镜像：前端构建产物 + Go 服务，最终只有一个容器。
#
# cex-go 进程同时提供：
#   /                前端静态文件（Nuxt SPA，未知路径回退到 index.html）
#   /v1/...          REST API
#   /v1/c2c/ws       C2C 订单聊天 WebSocket
#   /v1/c2c/uploads  聊天图片
#
# 前端在宿主机上先构建（docker-push.sh 会自动做）：
#   cd cex-nuxt && NUXT_PUBLIC_API_BASE= npm run generate   → .output/public
# 这样不用在镜像里重新 npm ci，构建快很多。
# 直接 docker compose build 之前，先确认 cex-nuxt/.output/public/index.html 存在。
#
# 日常用 docker-push.sh 构建并推送到腾讯云 TCR。

# ── 后端：Go 静态二进制 ────────────────────────────────────────────────
FROM golang:1.23-alpine AS build

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
# 国内网络默认走 goproxy.cn；外网可用 --build-arg GOPROXY=... 覆盖
ARG GOPROXY=https://goproxy.cn,direct

WORKDIR /src
COPY cex-go/go.mod cex-go/go.sum ./
RUN GOPROXY="$GOPROXY" go mod download
COPY cex-go/ ./
RUN go build -trimpath -ldflags="-s -w" -o /out/cex-go .

# ── 运行镜像 ───────────────────────────────────────────────────────────
FROM alpine:3.20

ENV TZ=Asia/Shanghai \
    CEX_STATIC_DIR=/app/web \
    CEX_UPLOAD_DIR=/app/data/uploads \
    CEX_ENV_FILE=/app/data/.env

# ca-certificates：访问 OKX / Sumsub / 汇率接口（HTTPS）；tzdata：日志时区
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=build /out/cex-go /usr/local/bin/cex-go
COPY cex-nuxt/.output/public /app/web
# 数据目录：compose 里 ./cex-go 挂到 /app/data，snapshots 单独挂
RUN mkdir -p /app/data/uploads /app/snapshots

EXPOSE 8080

# / 返回 index.html，HTTP 200 即视为健康；不用 /v1/health，
# 免得数据库短暂不可达就把容器标成 unhealthy。
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/ >/dev/null || exit 1

# 监听端口、静态目录、配置路径都由上面的 ENV 提供，没有命令行参数。
ENTRYPOINT ["/usr/local/bin/cex-go"]
