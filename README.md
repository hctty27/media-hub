# Media Hub

面向公众的图片 / 视频资源网站。前台公开浏览，后台由管理员登录管理；媒体文件仍保存在 Google Drive，网站通过服务端只读代理提供图片和支持 HTTP Range 的视频播放，不把 Drive OAuth 凭据暴露给访客。

> 前端采用 Vue 3 + TypeScript + Vite，后端采用 Go 单体服务 + PostgreSQL。Docker 构建时编译前端，并将静态文件嵌入 Go 二进制；生产环境仅运行一个应用容器，数据库复用服务器已有的 PostgreSQL 容器。

## 功能

- 公开首页、统一资源搜索与分类筛选、资源详情页。
- 一条资源支持多张图片、多段视频和图文混合。
- 搜索、分类筛选、浏览量、精选资源。
- 管理员密码登录、会话 Cookie、退出登录。
- Google Drive OAuth 只读授权，Refresh Token 使用 AES-256-GCM 加密后保存到 PostgreSQL。
- 指定一个 Drive 根文件夹：根目录的每个子文件夹形成一条资源，子文件夹内的图片和视频归入同一资源；根目录下的单个媒体文件各自成为一条资源。
- 同步不会自动公开资源。管理员需要逐条编辑标题、描述、分类，并勾选“发布到公开网站”。
- 公开图片使用带水印的预览图，原图仅管理员可访问；公开视频使用短时效 HMAC 签名的 Range 代理 URL，不暴露 Google Drive 文件 ID。
- robots.txt 禁止所有爬虫，停用 sitemap，并通过 X-Robots-Tag 声明不索引。
- Cloudflare WAF 规则需按 `mp.hcsi.cc` Host 限定：拦截已知 AI 爬虫 User-Agent，对常见自动化客户端发起 Managed Challenge。
- Docker Compose、健康检查、CI 和显式触发的 GHCR Release 工作流。

## 前端开发

Vue 前端工程位于 `frontend/`。Vue 已实现公开首页、统一资源列表、搜索、分页和资源详情；管理后台已实现登录、Google Drive 授权、同步、资源编辑与性能面板。所有正式站点路由由 Go 提供 Vue 构建产物。

本地开发需要 Node.js `^22.18.0 || >=24.12.0`：

```bash
cd frontend
npm ci
npm run typecheck
npm run dev
```

Vite 默认监听 `http://localhost:5173`，并将 `/api` 请求代理到本机 Go 服务 `http://127.0.0.1:8080`。生产 Docker 构建在 Node 阶段编译 Vue 静态资源，再由 Go 的 `embed` 编入最终二进制；最终镜像不运行 Node.js，也不增加前端容器。

本地直接执行 Go 编译或测试前，必须先构建并复制前端产物（Docker 与 CI 自动处理）：

```bash
(cd frontend && npm ci && npm run build)
mkdir -p internal/app/web/dist
cp -a frontend/dist/. internal/app/web/dist/
go test ./...
go build ./cmd/mediahub
```

Vue 公开页面及管理后台可通过 Vite 开发服务器配合现有 Go API 进行验收；本地 HTTP 登录需使用开发环境 COOKIE_SECURE=false，生产环境保持 true。

## 生产部署（Ubuntu + Docker Compose）

本项目建议部署到 `/home/project/media-hub`，并复用服务器已有的 PostgreSQL 容器 `postgres` 和 Docker 外部网络 `my-network`。Media Hub 使用独立数据库 `mediahub`，通过 `postgres:5432` 连接；应用容器和 PostgreSQL 容器都连接 `my-network`。本项目不创建 PostgreSQL 容器，也不映射应用宿主机端口，Cloudflare Tunnel 可通过容器名 `media-hub:8080` 访问应用。

### 1. 获取项目

```bash
mkdir -p /home/project
cd /home/project
git clone https://github.com/hctty27/media-hub.git
cd media-hub
```

如果目录已经存在，不要重复 clone，直接进入目录并执行 `git pull --ff-only origin main`。

### 2. 检查 Docker 网络

确认服务器现有的 PostgreSQL 容器和 Cloudflare Tunnel 容器都连接到外部网络 `my-network`：

```bash
docker network inspect my-network
docker inspect postgres --format '{{range $name, $net := .NetworkSettings.Networks}}{{println $name}}{{end}}'
docker ps --format 'table {{.Names}}\t{{.Networks}}' | grep -Ei 'cloudflared|tunnel'
```

如果 PostgreSQL 容器尚未连接 `my-network`，只在未连接时执行：

```bash
docker network connect my-network postgres
```

Cloudflare Tunnel 容器也必须连接 `my-network`，以便通过 `http://media-hub:8080` 访问应用。不要重复连接已经存在的网络。

### 3. 创建数据库和环境配置

在服务器现有 PostgreSQL 容器中创建独立数据库。继续使用现有的 PostgreSQL 用户 `root`，不创建新用户：

```bash
if [ "$(docker exec postgres psql -U root -d root -tAc "SELECT 1 FROM pg_database WHERE datname='mediahub'")" != "1" ]; then
  docker exec postgres createdb -U root -O root mediahub
else
  echo "数据库 mediahub 已存在，跳过创建"
fi
```

创建应用配置目录并复制模板：

```bash
mkdir -p backups logs
cp .env.example .env
```

生成两个不同的应用密钥：

```bash
openssl rand -hex 24
openssl rand -hex 32
```

按顺序将输出分别填入 `.env` 的：

- `ADMIN_PASSWORD`
- `APP_ENCRYPTION_KEY`

同时配置数据库连接，使用现有 PostgreSQL 容器的 root 密码：

```dotenv
DATABASE_URL=postgres://root:URL_ENCODED_ROOT_PASSWORD@postgres:5432/mediahub?sslmode=disable
```

将 `URL_ENCODED_ROOT_PASSWORD` 替换为实际密码；密码中的 `@`、`#`、`/`、`$` 等保留字符必须进行 URL 编码。不要把真实密码提交到 Git。

保留以下站点安全配置：

```dotenv
COOKIE_SECURE=true
SESSION_DAYS=30
```

OAuth 公开域名由 Go 服务从 Cloudflare 回源请求的 Host、X-Forwarded-Proto、CF-Connecting-IP 和 CF-Ray 自动识别，无需配置 PUBLIC_BASE_URL 或 GOOGLE_REDIRECT_URL。生产环境必须通过 Cloudflare Tunnel 访问，并保持 HTTPS。Google OAuth 回调地址会自动生成为当前域名下的 `/api/admin/drive/callback`。为保证撤销公开时缓存清理一致，公开缩略图共享缓存仅启用在规范域名 `mp.hcsi.cc`，其他子域名不进入共享缓存。

Google OAuth 的 Client ID 和 Client Secret 可先留空，网站基础部署成功后再配置。

```bash
chmod 600 .env
chmod 700 backups
```

本项目不再需要 `POSTGRES_PASSWORD`，也不再使用项目目录下的 `data/postgres`。

### GHCR 镜像发布与权限

生产部署不在服务器上构建镜像。发布仅允许 `main` 分支，支持两种显式触发方式：在 **Actions → Release → Run workflow** 中选择 `main` 并手动运行，或通过独立发布请求 PR 更新 `.github/release-request.txt`（每次使用新的请求标识）并合并至 `main`。普通代码合并不会触发 Release。两种方式均验证前端、Go 和 PostgreSQL 集成测试后才推送镜像；发布标签绑定触发提交的完整 SHA。验证通过后会发布：

- `ghcr.io/hctty27/media-hub:latest`
- `ghcr.io/hctty27/media-hub:sha-<commit>`

GHCR 新建的 Container package 默认是 Private。首次发布后，打开仓库的 **Packages → media-hub → Package settings → Change visibility**，将可见性改为 **Public**，服务器即可匿名拉取，不需要保存 GitHub Token。若希望保持 Private，则先使用具有 `read:packages` 权限的 Personal Access Token (classic) 登录：

```bash
echo "$GHCR_TOKEN" | docker login ghcr.io -u hctty27 --password-stdin
```

不要把 Token 写入仓库或提交到 Git。

### 4. 检查并启动

```bash
docker compose config --quiet
docker compose pull app
docker compose up -d --remove-orphans
docker compose ps
```

查看应用日志：

```bash
docker compose logs --tail=100 app
```

检查应用健康接口和共享 PostgreSQL：

```bash
docker compose exec app wget -qO- http://127.0.0.1:8080/api/health
docker exec postgres pg_isready -U root -d mediahub
```

应用首次连接空的 `mediahub` 数据库时，会自动执行内置 `schema.sql` 创建业务表和索引。

`--remove-orphans` 会清理本 Compose 项目中已不再定义的旧 PostgreSQL 服务容器。确认应用健康后，如果旧数据库数据确定不再需要，可检查并删除旧数据目录：

```bash
docker ps -a --filter name=media-hub-postgres
# 确认旧容器已不存在、数据已备份且不再需要后，再手动清理该目录。
```

不要删除服务器共享 PostgreSQL 自己的数据目录（例如 `/home/server/docker/postgres`）。

### 5. 配置 Cloudflare Tunnel

在 Cloudflare Dashboard 中：

1. 打开 **Networking → Tunnels**。
2. 选择服务器现有的 `hk-server` Tunnel。
3. 添加 **Published application**。
4. Hostname：`mp.hcsi.cc`。
5. Service URL：`http://media-hub:8080`。
6. 保存。

Cloudflare Tunnel 容器必须与 `media-hub` 容器共享 `my-network`。不要修改或删除现有 `tgb.hcsi.cc` 路由。

### 6. 验证网站

访问：

- 网站：`https://mp.hcsi.cc`
- 管理后台：`https://mp.hcsi.cc/admin`
- 健康检查：`https://mp.hcsi.cc/api/health`

后台密码为 `.env` 中的 `ADMIN_PASSWORD`。

## Google Drive 配置

1. 在 Google Cloud 项目中启用 Google Drive API。
2. 创建 OAuth Client ID，类型选择 Web application。
3. 在 Authorized redirect URIs 中添加：`https://mp.hcsi.cc/api/admin/drive/callback`。
4. 把 Client ID、Client Secret 填入服务器 `.env`。
5. 重建应用容器：`docker compose up -d app`。
6. 登录网站 `/admin`，点击“连接 Google Drive”，使用拥有目标目录访问权限的 Google 账号授权。
7. 将 Drive 根文件夹 ID 填入后台并保存，然后开始同步。

本应用请求 `drive.readonly`，用于读取 Drive 文件元数据和媒体内容，不会创建、修改或删除 Drive 文件。该 scope 属于 Google Drive restricted scope；如果 OAuth 应用面向外部用户分发，Google 可能要求额外验证。实际要求以 Google Cloud OAuth consent screen 和 Google 官方政策为准。

## 资源目录约定

```text
公开资源库/
├── 山野之间/
│   ├── 封面.jpg
│   ├── 徒步记录.mp4
│   └── 风景/01.jpg
├── 海岸线以北/
│   ├── 海边.mp4
│   └── 海岸照片.jpg
└── 城市夜景.mp4
```

- 一级子文件夹各自成为一条资源，子文件夹里的媒体（含更深层目录）归入对应资源。
- 根目录下的独立媒体文件各自成为一条资源。
- 其他格式文件和不可下载文件会跳过。
- 同步不会删除云盘文件、已建立的资源，也不会自动发布。
- 已经在后台手工修改过的资源标题和描述不会被下一次同步覆盖。

只把明确允许公开展示的内容放进这个根目录。网站公开意味着访客可以查看已发布资源的媒体内容。

## 后台操作

1. 打开 `/admin`，输入 `.env` 中的 `ADMIN_PASSWORD`。
2. 连接 Google Drive。
3. 填入公开资源库根目录 ID。
4. 点击“开始同步”。
5. 编辑资源标题、描述、分类。
6. 勾选“发布到公开网站”；需要首页推荐时再勾选“首页精选”。

## 运维与备份

```bash
docker compose ps
docker compose logs -f app
git pull --ff-only origin main
docker compose pull app
docker compose up -d --remove-orphans
docker exec postgres pg_dump -U root -d mediahub -Fc > "backups/mediahub-$(date +%F-%H%M%S).dump"
```

**重要：** `APP_ENCRYPTION_KEY` 必须和数据库中的加密 OAuth Token 一起备份。丢失该密钥后，已保存的 Drive Refresh Token 无法解密，需要重新授权。不要提交 `.env`、数据库备份或 OAuth 凭据到 Git。建议将数据库备份和密钥另存到另一处安全存储。

## 当前边界与后续增强

- 当前是单管理员密码模式，没有访客账号体系、评论或收藏同步。
- Drive 同步由管理员手动触发；没有定时同步和变更通知。
- 视频播放由应用服务器代理 Drive 流量，服务器出口带宽、Drive API 配额和 Google 下载限制会影响体验。高访问量时应增加 CDN / R2 缓存层。
- 图片公开预览使用 Google Drive 缩略图并由服务端添加水印、重新编码；它不是原图，原图公开代理会拒绝游客请求。
- 视频仍通过 Range 代理读取原始媒体。4 小时 HMAC 签名只限制链接有效期，不阻止持有有效链接的访客下载 MP4；要进一步提高下载门槛，需要迁移到 HLS（Cloudflare Stream 签名播放，或自建 FFmpeg + R2）。HLS 仍无法防止录屏或逐片保存。
- Cloudflare 防护规则限定 `mp.hcsi.cc`。不要在 `hcsi.cc` Zone 开启全站 Bot Fight Mode / AI Crawl Control，否则会影响 `tgb`、`stock`、`cpa`、`cuk` 等同 Zone 子域名。详见 [媒体保护说明](docs/MEDIA_PROTECTION.md)。

## 性能优化

复用 Google Drive OAuth 客户端和连接池，刷新令牌加密持久化；缩略图使用 32 MiB 有界内存 LRU 缓存（24 小时有效期，单条最多 1 MiB），短期缩略图链接失败后重新获取。原文件仍以 HTTP Range 流式读取，不落盘。公开列表每页 24 条，后台每页 30 条，详情分批展示，视频默认不预加载。后台提供进程级性能计数。

公开缩略图 CDN 使用独立 `/api/public/thumbnails/{resource}/{asset}` 路径，原图及后台不进入共享缓存。配置方式、撤销公开的边界及验证步骤见 [Cloudflare 缩略图缓存](docs/CLOUDFLARE_THUMBNAILS.md)。
