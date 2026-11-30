# Media Hub

面向公众的图片 / 视频资源网站。前台公开浏览，后台由管理员登录管理；媒体文件仍保存在 Google Drive，网站通过服务端只读代理提供图片和支持 HTTP Range 的视频播放，不把 Drive OAuth 凭据暴露给访客。

> 当前版本是可部署的第一版 MVP：Go 单体服务 + PostgreSQL + 原生 HTML/CSS/JavaScript。前端静态文件嵌入 Go 二进制，部署只需要一个应用容器和一个数据库容器。

## 功能

- 公开首页、分类、图片列表、视频列表、资源详情页。
- 一条资源支持多张图片、多段视频和图文混合。
- 搜索、分类筛选、浏览量、精选资源。
- 管理员密码登录、会话 Cookie、退出登录。
- Google Drive OAuth 只读授权，Refresh Token 使用 AES-256-GCM 加密后保存到 PostgreSQL。
- 指定一个 Drive 根文件夹：根目录的每个子文件夹形成一条资源，子文件夹内的图片和视频归入同一资源；根目录下的单个媒体文件各自形成一条资源。
- 同步不会自动公开资源。管理员需要逐条编辑标题、描述、分类，并勾选“发布到公开网站”。
- 图片原图代理、视频 Range 请求代理、公开资源详情 SEO 标题、robots.txt 和 sitemap.xml。
- Docker Compose、健康检查、CI 和仅手动触发的 GHCR Release 工作流。

## 项目目录与数据持久化

项目运行数据统一放在项目目录下，便于检查、备份和迁移：

```text
media-hub/
├── compose.yaml
├── .env
├── data/
│   └── postgres/    # PostgreSQL 持久化数据
├── backups/         # 数据库备份文件
└── logs/            # 可选的本地日志目录
```

PostgreSQL 使用 Compose 相对路径绑定挂载 `./data/postgres:/var/lib/postgresql`。相对路径以 `compose.yaml` 所在目录为基准。数据库容器重建后，数据仍保留在项目目录的 `data/postgres` 中。

`data/`、`backups/`、`logs/` 和 `.env` 均已加入 Git 忽略规则，不会随正常 Git 提交上传。

## 本地启动

要求：Go 1.23+、Docker Compose v2（如果使用容器部署）。

```bash
cp .env.example .env
openssl rand -hex 24    # POSTGRES_PASSWORD
openssl rand -base64 24 # ADMIN_PASSWORD
openssl rand -hex 32    # APP_ENCRYPTION_KEY
```

把三个独立值分别填入 `.env`，不要重复使用同一个值。然后创建项目数据目录：

```bash
mkdir -p data/postgres backups logs
chmod 600 .env
chmod 700 backups
docker compose up -d --build
docker compose ps
docker compose logs -f app
```

默认本机地址：`http://127.0.0.1:8088`。初次部署默认只绑定回环地址，建议通过 Nginx / Caddy / Cloudflare Tunnel 提供 HTTPS。若直接在本地 HTTP 调试，把 `COOKIE_SECURE=false`；公网 HTTPS 必须保持 `COOKIE_SECURE=true`。

**重要：** 不要删除 `data/postgres`。它是数据库的真实数据目录。迁移或恢复前先停止服务并做好备份。

## Google Drive 配置

1. 在 Google Cloud 项目中启用 Google Drive API。
2. 创建 OAuth Client ID，类型选择 Web application。
3. 在 Authorized redirect URIs 中添加与 `.env` 完全一致的地址，例如 `https://media.example.com/api/admin/drive/callback`。
4. 把 OAuth Client ID、Client Secret 和 Redirect URL 填入 `.env`。
5. 重新创建应用容器：`docker compose up -d --build app`。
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

建议只把明确允许公开展示的内容放进这个根目录。网站公开意味着访客可以查看已发布资源的媒体内容。

## 后台操作

1. 打开 `/admin`，输入 `.env` 中的 `ADMIN_PASSWORD`。
2. 连接 Google Drive。
3. 填入公开资源库根目录 ID。
4. 点击“开始同步”。
5. 编辑资源标题、描述、分类。
6. 勾选“发布到公开网站”；需要首页推荐时再勾选“首页精选”。

## 运维

```bash
docker compose ps
docker compose logs -f app
git pull --ff-only origin main
docker compose up -d --build
docker compose exec -T postgres pg_dump -U mediahub mediahub > "backups/mediahub-$(date +%F-%H%M%S).sql"
```

**重要：** `APP_ENCRYPTION_KEY` 必须和数据库中的加密 OAuth Token 一起备份。丢失该密钥后，已保存的 Drive Refresh Token 无法解密，需要重新授权。不要提交 `.env`、数据库备份或 OAuth 凭据到 Git。

## 当前边界与后续增强

- 当前是单管理员密码模式，没有访客账号体系、评论或收藏同步。
- Drive 同步由管理员手动触发；没有定时同步和变更通知。
- 视频播放由应用服务器代理 Drive 流量，服务器出口带宽、Drive API 配额和 Google 下载限制会影响体验。高访问量时应增加 CDN / R2 缓存层。
- 当前不转码、不压缩原始媒体。
