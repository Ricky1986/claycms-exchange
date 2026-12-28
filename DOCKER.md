# Docker 单镜像部署

只跑一个容器：

| 内容 | 说明 |
| --- | --- |
| 前端 | `cex-nuxt` 的静态构建产物（`nuxt generate`），由 Go 进程直接服务 |
| 后端 | `cex-go`：`/v1/...` REST API、`/v1/c2c/ws` 聊天 WebSocket、`/v1/c2c/uploads` 聊天图片 |
| 端口 | 容器内 `8080`，宿主机只绑 `127.0.0.1:8788` |
| 数据 | `cex-go/.env`、`cex-go/uploads/`、`cex-go/snapshots/`，通过 bind mount 持久化 |
| 数据库 | 不在容器里，用外部 MySQL/MariaDB |

前端是 `ssr: false` 的 Nuxt SPA，`/swap`、`/order/<orderNo>` 这类路径在磁盘上没有
对应文件，Go 进程会把它们回退到 `index.html`，直接刷新不会 404。`/v1` 下不存在的
接口仍然返回真正的 404 JSON，不会被前端路由吞掉。

## 前置

- 构建机：Docker Desktop（`docker-push.sh` 会自动尝试启动）+ Node.js 20 以上。
  前端在宿主机上构建，镜像只装 `.output/public/` 的产物，不在容器里重新装依赖。
- 服务器：Docker Engine + Compose v2。
- 一个容器能连到的 MySQL/MariaDB；库不存在时 cex-go 会自动建库建表。
- 首次构建时如果 `cex-nuxt/node_modules` 不存在，脚本会自动 `npm ci`。

## 本机构建并推送到 TCR

在项目根目录（Git Bash）：

```bash
./docker-push.sh
```

脚本依次做：前端 `npm run generate` → `docker compose build` → 打标签 → 登录 TCR →
`docker push`。

前端以同源方式构建（`NUXT_PUBLIC_API_BASE` 置空），请求直接打到当前域名下的
`/v1/...`，WebSocket 也会按当前页面的 `http/https` 自动推出 `ws/wss` 地址。

> 直接运行 `docker compose build` 也可以，但前提是 `cex-nuxt/.output/public/index.html`
> 已经存在（先手动执行过 `cd cex-nuxt && NUXT_PUBLIC_API_BASE= npm run generate`）。
> 注意要用 `generate`，`npm run build` 产出的是 Node server，没有静态 `index.html`。
> 日常用脚本即可。

默认推到：

```text
ccr.ccs.tencentyun.com/keleiyun/claycms-exchange:latest
```

可用环境变量覆盖：

```bash
TCR_REGISTRY=... TCR_NAMESPACE=... TCR_USERNAME=... ./docker-push.sh
```

登录密码交互输入，密码留空则沿用本机已有凭据。

## 服务器首次部署

以 Linux 服务器、部署目录 `/opt/claycms-exchange` 为例。

### 1. 建目录并放部署文件

```bash
sudo mkdir -p /opt/claycms-exchange
sudo chown "$USER" /opt/claycms-exchange
```

在本机项目根目录，把三个部署文件传上去：

```bash
SERVER=user@你的服务器
scp docker-compose.yml docker-compose.prod.yml docker-pull.sh \
  $SERVER:/opt/claycms-exchange/
```

compose 会把服务器上的 `./cex-go` 目录挂进容器的 `/app/data`（配置和上传图片都在
里面），所以这个目录要在：

```bash
ssh $SERVER 'mkdir -p /opt/claycms-exchange/cex-go/uploads /opt/claycms-exchange/cex-go/snapshots'
```

### 2. 放好配置

把本机的 `cex-go/.env` 传上去（也可以照 `cex-go/.env.example` 在服务器上新建）：

```bash
scp cex-go/.env $SERVER:/opt/claycms-exchange/cex-go/.env
ssh $SERVER 'chmod 600 /opt/claycms-exchange/cex-go/.env'
```

**数据库地址要改。** 容器里的 `localhost` 指的是容器自己，不是宿主机：

- MySQL 在另一台机器 / 云数据库：写那台机器的地址。
- MySQL 就在宿主机：写 `host.docker.internal`（compose 里已经加了
  `host-gateway` 映射），或者宿主机的局域网 IP。

`.env` 不存在也能启动，但会连默认的 `localhost:3306` root 空密码；生产环境请显式配置。

### 3. 登录并启动

```bash
ssh $SERVER
cd /opt/claycms-exchange
chmod +x docker-pull.sh
./docker-pull.sh
```

脚本会登录 TCR、`docker compose pull`、`up -d --no-build`，最后打印 `docker compose ps`。
私有仓库必须登录；公开仓库可以跳过。

等价的纯命令：

```bash
docker login ccr.ccs.tencentyun.com --username=<腾讯云账号ID>
docker compose -f docker-compose.yml -f docker-compose.prod.yml pull
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --no-build
```

`--no-build` 不能省：基础 compose 里留着 `build:`，不加的话镜像缺失时可能转去本地构建。

### 4. 验证

```bash
curl -I http://127.0.0.1:8788/                  # 200，返回 index.html
curl -s http://127.0.0.1:8788/v1/health         # {"status":"ok"}（需要数据库可达）
curl -s http://127.0.0.1:8788/v1/ticker         # 行情接口
docker compose -f docker-compose.yml -f docker-compose.prod.yml ps
```

容器状态应为 `Up (healthy)`。健康检查看的是 `/`，数据库短暂不可达不会让容器被标成
unhealthy；数据库问题看 `docker compose logs cex`。

## 公网访问

compose 只绑回环地址，公网映射指向 `127.0.0.1:8788` 即可。宿主机已有 Nginx 时：

```nginx
server {
    listen 80;
    server_name exchange.example.com;

    location / {
        proxy_pass http://127.0.0.1:8788;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 60s;
        client_max_body_size 8m;    # 聊天图片默认单张上限 5 MiB
    }

    # C2C 订单聊天 WebSocket
    location /v1/c2c/ws {
        proxy_pass http://127.0.0.1:8788;
        proxy_http_version 1.1;
        proxy_set_header Upgrade    $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host       $host;
        proxy_set_header X-Real-IP  $remote_addr;
        proxy_read_timeout 3600s;
    }
}
```

WebSocket 那段不能省：少了 `Upgrade` / `Connection`，聊天会一直重连。启用了 HTTPS 时
记得把 `X-Forwarded-Proto` 一并传下去，前端会自动改用 `wss://`。

## 数据与持久化

| 宿主机 | 容器内 | 用途 |
| --- | --- | --- |
| `cex-go/.env` | `/app/data/.env` | 数据库、JWT、OKX、Sumsub 等配置（`CEX_ENV_FILE`） |
| `cex-go/uploads/` | `/app/data/uploads/` | C2C 聊天图片（`CEX_UPLOAD_DIR`） |
| `cex-go/snapshots/` | `/app/snapshots/` | 汇率历史快照 |

整个 `cex-go/` 目录挂进 `/app/data`，和本地 `go run .` 共用同一份配置与图片。
容器以 root 运行，写入的文件在宿主机上也属于 root。备份直接拷这几个路径即可。

## 更新

本机改完代码：

```bash
./docker-push.sh
```

服务器：

```bash
cd /opt/claycms-exchange
./docker-pull.sh
```

前端产物在镜像里，所以改任何前端代码都必须重新构建、推送、拉取。只改 `.env` 或
上传的图片不用重建，直接重启：

```bash
docker compose restart cex
```

## 前后端分域部署

默认构建时把 `NUXT_PUBLIC_API_BASE` 置空，前端请求同源的 `/v1/...`。如果页面和 API
不在同一个域，构建前指定（只写基址、不带路径）：

```bash
NUXT_PUBLIC_API_BASE=https://api.example.com ./docker-push.sh
```

此时后端要允许这个来源：`CEX_CORS_ORIGIN=https://exchange.example.com`（WebSocket
握手也校验这一项）。

## 常见问题

- **前端依赖安装超时**：默认走 `registry.npmmirror.com`，外网环境可以
  `NPM_REGISTRY=https://registry.npmjs.org ./docker-push.sh`。已有 `node_modules`
  时不会重新安装。
- **容器起来就退出，日志 `初始化数据库失败`**：`.env` 里的 `CEX_DB_HOST` 指向了
  容器里的 `localhost`。改成数据库真实地址或 `host.docker.internal`，再
  `docker compose restart cex`。
- **页面能开但接口全 404 / 502**：先看 `docker compose logs cex`；再确认反向代理
  把 `/v1/` 也转给了这个容器，不要只转 `/`。
- **刷新 `/swap`、`/order/xxx` 404**：宿主机的反向代理没有把全部路径转给容器，
  或者直接用了纯静态文件服务器。单镜像里 Go 已经处理回退，把所有请求都
  `proxy_pass http://127.0.0.1:8788` 即可。
- **聊天一直显示重连**：Nginx 缺 WebSocket 升级头，或 `CEX_CORS_ORIGIN` 与页面
  域名不一致，参照上面的 Nginx 配置。
- **上传图片返回 413**：Nginx 的 `client_max_body_size` 太小，调到 `8m`。
- **`port is already allocated`**：宿主机端口被别的进程/项目占用。`ss -lntp | grep 8788`
  查出来后停掉它，或把 compose 里的 `8788` 换成别的空闲端口（容器内始终是 8080，
  Nginx 的反代地址要跟着改）。
- **镜像拉取失败**：确认 `docker login` 过、TCR 命名空间和镜像名拼写正确
  （`keleiyun/claycms-exchange:latest`）。
