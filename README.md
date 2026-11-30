# Media Hub

面向公众的图片 / 视频资源网站。前台公开浏览，后台由管理员登录管理；媒体文件仍保存在 Google Drive，网站通过服务端只读代理提供图片和支持 HTTP Range 的视频播放，不把 Drive OAuth 凭据暴露给访客。

> 当前版本是可部署的第一版 MVP：Go 单体服务 + PostgreSQL + 原生 HTML/CSS/JavaScript。前端静态文件嵌入 Go 二进制，部署只需要一个应用容器和一个数据库容器。

## 功能

- 公开首页、分类、图片列表、视频列表、资源详情页。
- 一条资源支持多张图片、多段视频和图文混合。
- 搜索、分类筛选、浏览量、精选资源。
- 管理员密码登录、会话 Cookie、退出登录。
- Google Drive OAuth 只读授权，Refresh Token 使用 AES-256-GCM 加密后保存到 PostgreSQL。
- 指定一个 Drive 根文件夹：根目录的每个子文件夹形成一条资源，子文件夹内的图片和视频归入同一资源；根目录下的单个媒体文件各自成为一条资源。
- 同步不会自动公开资源。管理员需要逐条编辑标题、描述、分类，并勾选“发布到公开网站”。
- 图片原图代理、视频 Range 请求代理、公开资源详情 SEO 标题、robots.txt 和 sitemap.xml。
- Docker Compose、健康检查、CI 和仅手动触发的 GHCR Release 工作流。

## 生产部署（Ubuntu + Docker Compose）

本项目建议部署到 `/home/project/media-hub`，并复用服务器已有的 Docker 外部网络 `my-network`。应用容器连接 `internal` 和 `my-network`；PostgreSQL 只连接 `internal`。不映射宿主机端口，Cloudflare Tunnel 可通过容器名 `media-hub:8080` 访问应用。

### 1. 获取项目

```bash
mkdir -p /home/project
cd /home/project
git clone https://github.com/hctty27/media-hub.git
cd media-hub
```

如果目录已经存在，不要重复 clone，直接进入目录并执行 `git pull --ff-only origin main`。

### 2. 检查 Docker 网络

```bash
docker network inspect my-network
docker ps --format 'table {{.Names}}\\t{{.Networks}}' | grep -Ei 'cloudflared|tunnel'
```

确保运行 Cloudflare Tunnel 的容器也连接了 `my-network`。如果网络不存在，先确认没有拼错现有网络名称，再创建：

```bash
docker network create my-network
```

### 3. 创建环境配置和数据目录

```bash
mkdir -p data/postgres backups logs
cp .env.example .env
```

生成三个不同的随机值：

```bash
openssl rand -hex 24
openssl rand -hex 24
openssl rand -hex 32
```

按顺序将输出分别填入 `.env` 的：

- `POSTGRES_PASSWORD`
- `ADMIN_PASSWORD`
- `APP_ENCRYPTION_KEY`

保留以下公开站点配置：

```dotenv
COOKIE_SECURE=true
SESSION_DAYS=30
PUBLIC_BASE_URL=https://media.hcsi.cc
GOOGLE_REDIRECT_URL=https://media.hcsi.cc/api/admin/drive/callback
```

Google OAuth 的 Client ID 和 Client Secret 可先留空，网站基础部署成功后再配置。

```bash
chmod 600 .env
chmod 700 backups
```

### 4. 检查并启动

```bash
docker compose config --quiet
docker compose up -d --build
docker compose ps
```

查看日志：

```bash
docker compose logs --tail=100 postgres
docker compose logs --tail=100 app
```

检查应用健康接口：

```bash
docker compose exec app wget -qO- http://127.0.0.1:8080/api/health
```

PostgreSQL 数据保存在项目目录的 `data/postgres`，不是 Docker 命名卷。不要删除该目录。

### 5. 配置 Cloudflare Tunnel

在 Cloudflare Dashboard 中：

1. 打开 **Networking → Tunnels**。
2. 选择服务器现有的 `hk-server` Tunnel。
3. 添加 **Published application**。
4. Hostname：`media.hcsi.cc`。
5. Service URL：`http://media-hub:8080`。
6. 保存。

Cloudflare Tunnel 容器必须与 `media-hub` 容器共享 `my-network`。不要修改或删除现有 `tgb.hcsi.cc` 路由。

### 6. 验证网站

访问：

- 网站：`https://media.hcsi.cc`
- 管理后台：`https://media.hcsi.cc/admin`
- 健康检查：`https://media.hcsi.cc/api/health`

后台密码为 `.env` 中的 `ADMIN_PASSWORD`。

## Google Drive 配置

1. 在 Google Cloud 项目中启用 Google Drive API。
2. 创建 OAuth Client ID，类型选择 Web application。
3. 在 Authorized redirect URIs 中添加：`https://media.hcsi.cc/api/admin/drive/callback`。
4. 把 Client ID、Client Secret 填入服务器 `.env`。
5. 重建应用容器：`docker compose up -d --build app`。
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
docker compose up -d --build
docker compose exec -T postgres pg_dump -U mediahub mediahub > "backups/mediahub-$(date +%F-%H%M%S).sql"
```

**重要：** `APP_ENCRYPTION_KEY` 必须和数据库中的加密 OAuth Token 一起备份。丢失该密钥后，已保存的 Drive Refresh Token 无法解密，需要重新授权。不要提交 `.env`、数据库备份或 OAuth 凭据到 Git。建议将数据库备份和密钥另存到另一处安全存储。

## 当前边界与后续增强

- 当前是单管理员密码模式，没有访客账号体系、评论或收藏同步。
- Drive 同步由管理员手动触发；没有定时同步和变更通知。
- 视频播放由应用服务器代理 Drive 流量，服务器出口带宽、Drive API 配额和 Google 下载限制会影响体验。高访问量时应增加 CDN / R2 缓存层。
- 当前不转码、不压缩原始媒体。

## 性能优化

复用 Google Drive OAuth 客户端和连接池，刷新令牌加密持久化；缩略图使用 32 MiB 有界内存 LRU 缓存（24 小时有效期，单条最多 1 MiB），短期缩略图链接失败后重新获取。原文件仍以 HTTP Range 流式读取，不落盘。公开列表每页 24 条，后台每页 30 条，详情分批展示，视频默认不预加载。后台提供进程级性能计数。
