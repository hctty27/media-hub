# Media Hub 前端迁移方案：原生 JavaScript → Vue 3 + TypeScript + Vite

> 状态：方案阶段，尚未修改生产前端、Go API、数据库或部署配置。  
> 目标：只替换前端工程化与页面实现，保留现有 Go 单体服务、PostgreSQL、Google Drive 集成和单容器部署方式。

## 1. 现状与迁移原因

当前前端位于 `internal/app/web/`：

- `index.html`：单页 HTML 入口。
- `app.js`：约 336 行，集中处理路由、状态、API 请求、页面模板和事件绑定。
- `styles.css`：页面样式。
- `static.go`：从 Go embed 文件系统读取前端文件，并为资源详情页注入 SEO title / description。

当前原生 JS 已经覆盖首页、图片/视频列表、搜索、详情、灯箱、管理员登录、Google Drive 授权与同步、资源编辑和性能数据。问题不是功能不可实现，而是页面渲染、状态和事件处理集中在一个文件中；后续增加筛选、媒体浏览、后台管理功能时，维护和回归成本会持续上升。

迁移应解决组件复用、状态边界、TypeScript 类型约束和自动化检查问题，不以更换视觉风格或重写后端为目标。

## 2. 目标技术栈

| 层次 | 选择 | 说明 |
|---|---|---|
| UI 框架 | Vue 3 | 使用 Composition API 与单文件组件 |
| 语言 | TypeScript | 为 API 响应、资源、媒体文件和管理状态定义类型 |
| 构建工具 | Vite | 开发服务器、生产构建和静态资源哈希 |
| 路由 | Vue Router 4（history 模式） | 保留 `/`、`/videos`、`/photos`、`/resources/:slug`、`/admin` |
| 状态 | Pinia（仅共享状态使用） | 用户会话状态、全局筛选条件或同步状态确有跨组件共享需求时使用；局部表单状态留在组件内 |
| 测试 | Vitest + Vue Test Utils | 覆盖 API 封装、关键组件和页面逻辑 |
| 样式 | 沿用现有 CSS，逐步按组件拆分 | 第一阶段不引入大型 UI 组件库，不主动重做视觉设计 |
| 后端 | 现有 Go 服务 | 不引入 Node 运行时服务，不改变 API 和数据库 |

不引入 Nuxt、SSR 服务、独立前端容器或第二套后端。Media Hub 当前是 Go 提供 API 和静态资源的单体应用，Vue 通过 Vite 构建成静态文件即可满足需求。

## 3. 目标目录结构

建议迁移完成后采用以下结构（具体文件可按实现过程微调）：

```text
frontend/
├── index.html
├── package.json
├── package-lock.json
├── tsconfig.json
├── vite.config.ts
└── src/
    ├── main.ts
    ├── App.vue
    ├── router/
    │   └── index.ts
    ├── api/
    │   ├── client.ts
    │   ├── public.ts
    │   └── admin.ts
    ├── types/
    │   ├── resource.ts
    │   ├── asset.ts
    │   └── api.ts
    ├── components/
    │   ├── AppHeader.vue
    │   ├── AppFooter.vue
    │   ├── ResourceCard.vue
    │   ├── ResourceGrid.vue
    │   ├── CategoryChips.vue
    │   ├── Pagination.vue
    │   ├── MediaGallery.vue
    │   ├── ImageLightbox.vue
    │   └── admin/
    │       ├── DriveConnectionPanel.vue
    │       ├── SyncStatus.vue
    │       ├── PerformancePanel.vue
    │       └── ResourceEditor.vue
    ├── pages/
    │   ├── HomePage.vue
    │   ├── VideosPage.vue
    │   ├── PhotosPage.vue
    │   ├── ResourceDetailPage.vue
    │   ├── AdminLoginPage.vue
    │   └── AdminPage.vue
    ├── stores/
    │   └── admin.ts
    └── styles/
        ├── main.css
        └── components.css

internal/app/
├── ...现有 Go 代码...
└── web/
    └── dist/                 # Vite 构建产物，由 Docker 构建阶段生成
        ├── index.html
        └── assets/
```

旧的 `internal/app/web/app.js`、`index.html`、`styles.css` 只在新前端完整接管并通过验收后删除，避免迁移中途出现线上空白页。

## 4. 页面与功能迁移清单

### 4.1 公开站点

| 页面/模块 | 必须保留的行为 |
|---|---|
| 首页 `/` | Hero、统计、分类入口、编辑精选、最近更新 |
| 视频 `/videos` | 视频资源筛选、分类、排序、搜索、分页 |
| 图片 `/photos` | 图片资源筛选、分类、排序、搜索、分页 |
| 搜索 | 沿用现有查询参数和服务端分页语义 |
| 资源详情 `/resources/:slug` | 标题、描述、分类、浏览量、媒体列表、分批加载 |
| 图片灯箱 | 原图打开、标题说明、关闭、键盘操作和移动端适配 |
| 视频播放 | 保留原生 video 播放、poster、preload 策略和服务端 Range 流式代理 |
| 通用布局 | Header、移动端导航、Footer、空状态、错误状态和加载状态 |

### 4.2 管理后台

| 模块 | 必须保留的行为 |
|---|---|
| 登录/退出 | 继续使用服务端 Session Cookie；前端不保存管理员密码或 OAuth Token |
| Google Drive | 连接、重新授权、断开授权和连接状态展示 |
| 根目录设置 | 保存 Google Drive 根文件夹 ID |
| 同步 | 手动启动、轮询同步状态、显示成功数量和错误信息 |
| 资源目录 | 搜索、分页、封面和资源统计 |
| 资源编辑 | 标题、描述、分类、是否公开、是否首页精选 |
| 性能面板 | 继续展示现有性能 API 返回的指标 |

Google OAuth 跳转仍由 Go 后端处理；前端只访问现有同源接口，不接触 Client Secret、Refresh Token 或加密密钥。

## 5. API 与数据契约：保持不变

迁移阶段不修改以下接口路径、HTTP 方法、认证方式和业务语义：

### 公开接口

- `GET /api/public/categories`
- `GET /api/public/resources`
- `GET /api/public/resources/{slug}`
- `GET /api/public/assets/{id}/content`

### 管理接口

- `POST /api/admin/login`
- `POST /api/admin/logout`
- `GET /api/admin/me`
- `GET /api/admin/resources`
- `PATCH /api/admin/resources/{id}`
- `GET /api/admin/performance`
- `GET /api/admin/drive/status`
- `GET /api/admin/drive/connect`
- `GET /api/admin/drive/callback`
- `POST /api/admin/drive/disconnect`
- `POST /api/admin/settings/root-folder`
- `POST /api/admin/sync`
- `GET /api/admin/sync/status`

在 `frontend/src/types/` 中按当前 Go JSON 响应定义 TypeScript 类型；类型应以实际 API 响应为准，不为了迁就前端而修改后端字段。统一 API client 继续使用 `credentials: 'same-origin'`，统一处理 JSON、HTTP 错误和超时；不引入跨域 API 地址。

## 6. Go embed 与路由集成

这是迁移中最关键的集成点。

1. Vite 的生产输出写入 `internal/app/web/dist/`，并使用根路径 `base: '/'`。当前站点部署在域名根路径，不能错误地生成相对资源路径。
2. Go 继续通过 `embed.FS` 将前端产物编入最终二进制；运行时不需要 Node.js。
3. `static.go` 改为从嵌入的 dist 文件系统读取 `index.html` 和构建后的静态资源，不再假定只有固定的 `app.js`、`styles.css` 文件名。
4. Vite 生成的带哈希静态资源使用长期缓存和 `immutable`；HTML 使用 `no-cache`，避免发布后浏览器继续引用旧入口。
5. 未命中 API、健康检查、`robots.txt`、`sitemap.xml` 和静态文件的前端页面请求，才回退到 SPA 的 `index.html`。不得让 SPA fallback 吞掉不存在的 API 请求。
6. 保留当前资源详情页的服务端 SEO title、description 和 Open Graph 元数据注入。Vite 构建后的 HTML 仍需保留 Go 可替换的占位符。
7. 保留当前安全响应头和同源 CSP；不使用运行时模板编译、内联脚本或不必要的 `unsafe-eval`。

Vue Router 使用 history 模式以保留干净 URL。Go 必须继续为所有有效前端路由提供 index.html；新增嵌套路由时同步补充服务端 fallback 测试。

## 7. Docker、Compose 与 CI/CD

### Dockerfile

改为多阶段构建：

1. Node 构建阶段：安装锁文件依赖，运行 TypeScript 检查和 Vite build。
2. Go 构建阶段：复制 Go 源码及前一阶段生成的 `web/dist`，执行 `go build`。
3. 最终运行阶段：只复制 Go 二进制和运行所需证书/时区文件。

最终镜像仍然只运行一个 Go 进程；Node/npm 只存在于构建阶段。

### Compose

继续使用仓库现有的 **`compose.yaml`**：

- 服务名仍为 `app`，容器名仍为 `media-hub`。
- 端口、环境变量、健康检查和外部网络 `my-network` 不变。
- 不新增前端服务、不新增宿主机端口、不要求单独部署静态站点。
- 数据库继续复用现有 PostgreSQL，不创建新数据库容器。

### CI / Release

- PR 和 main CI：Node 依赖安装、`vue-tsc --noEmit`、前端 build、Go test、Go build。
- Docker Release：使用新的多阶段 Dockerfile 构建并发布 GHCR 镜像。
- 发布仍遵循当前仓库的手动发布策略；不因前端迁移自动改变发布触发方式。
- `package-lock.json` 必须提交，CI 使用 `npm ci`，保证依赖可复现。

## 8. 分阶段实施

### 阶段 0：基线确认（方案阶段）

- 记录当前页面和关键交互基线。
- 对照 Go API 核对字段、错误响应、Session Cookie 和视频 Range 行为。
- 明确不改数据库、不改业务 API、不改 Compose 部署拓扑。

交付：本迁移方案。

### 阶段 1：前端工程骨架与构建链路

- 新建 Vue 3 + TypeScript + Vite 工程。
- 配置 Vue Router、基础 API client、类型目录和基础样式入口。
- 配置 Vite 输出目录与 Go embed 路径。
- 调整 Docker 多阶段构建和 CI，使前端与 Go 都能通过构建检查。
- 暂不删除旧前端，确保回滚路径存在。

验收：镜像能构建并启动；Go 健康检查、数据库连接和现有页面仍正常；新前端工程 typecheck/build 通过。

### 阶段 2：迁移公开页面

- 先迁移公共布局、首页、图片/视频列表、搜索和分页。
- 再迁移资源详情、分批加载、灯箱和视频播放。
- 保留现有 CSS 视觉语言，不在功能迁移中夹带大规模 UI 改版。

验收：所有公开 URL 可直接访问和刷新；搜索、分类、排序、分页结果一致；视频拖动进度条和 Range 播放正常；详情 SEO 元数据正确。

### 阶段 3：迁移管理后台

- 迁移登录、退出、Session 检查。
- 迁移 Drive 授权状态、连接/断开、根目录保存。
- 迁移同步启动、状态轮询、错误展示。
- 迁移资源检索、分页、编辑、发布/精选开关和性能面板。

验收：完整跑通登录、授权回调、同步、资源编辑和退出；刷新后台后 Session 行为与旧版一致。

### 阶段 4：清理与发布

- 删除旧原生 JS/CSS/HTML 和兼容代码。
- 补齐关键组件/页面测试和部署文档。
- 验证最终镜像中只有 Go 运行时，不包含 Node 服务。
- 在独立 PR 中完成验收，再按仓库现有流程手动发布。

验收：无旧前端引用；CI 全绿；生产容器、域名、数据库、OAuth 回调和 Cloudflare Tunnel 配置均无需改变。

## 9. 回归测试与发布门槛

每个阶段至少验证：

- `GET /`、`/videos`、`/photos`、`/resources/{slug}`、`/admin` 直接访问和浏览器刷新。
- 未登录访问管理接口返回原有认证错误；登录后 Cookie 在刷新后有效；退出后失效。
- 搜索、分类、排序、分页和空结果。
- 图片缩略图、原图、灯箱关闭；视频播放、拖动和 Range 响应。
- Drive OAuth 授权回调、同步状态轮询和错误显示。
- 标题、描述、分类、公开状态和精选状态保存后刷新仍一致。
- `/api/health`、`robots.txt`、`sitemap.xml` 和资源详情 SEO。
- CSP、同源请求、敏感 Token 不进入前端 bundle。
- Docker 最终镜像只运行 Go 应用；`compose.yaml` 无需增加服务或端口。

任何阶段未通过验收，不合并该阶段 PR；生产环境继续使用上一个稳定镜像。回滚方式是重新部署上一个 GHCR 镜像，不涉及数据库回滚。

## 10. 明确不在本次范围内

- 不改 Go API、数据库表结构、数据内容和 Google Drive 同步逻辑。
- 不将媒体文件搬到服务器本地，不改变 Google Drive 代理和视频 Range 机制。
- 不增加 Redis、独立 Node 服务、SSR 服务或新的基础设施。
- 不更换现有品牌、配色和整体视觉风格；视觉改版应单独立项。
- 不在迁移过程中增加用户注册、评论、收藏等新业务功能。

## 11. 最终交付标准

迁移完成后，开发者使用 Node.js 安装前端依赖并启动 Vite 开发服务器；生产环境仍然只需原有 Docker Compose 命令构建和启动一个 Go 应用容器。前端代码按页面、组件、API、类型和状态分层，所有现有业务功能与 URL 保持兼容。
