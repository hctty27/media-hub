# MediaHub 媒体保护与反爬虫

本文记录 MediaHub（`https://mp.hcsi.cc`）的公开媒体保护边界、Cloudflare 规则和后续视频保护方案。

## 当前已实现

### 公开图片

- 公开资源列表和画廊使用独立的 Google Drive 缩略图代理，缩略图不加水印。
- 点击图片时，公开资源详情 API 提供带 HMAC 签名的高清图片代理地址，有效期为 4 小时。
- `/api/public/assets/{id}/content` 仅对已公开资源中的图片和视频开放；图片通过服务端调用 Google Drive `files.get?alt=media` 流式转发，支持 HTTP Range。
- 浏览器只会看到 MediaHub 自己的代理 URL，不会拿到 Google Drive 文件 ID、短时效 thumbnailLink 或 OAuth 凭据。
- 管理后台继续使用原有管理员鉴权媒体接口。

高清原图经 MediaHub 代理传输，不会写入服务器磁盘；响应使用 `private, no-cache`，不允许共享 CDN 缓存签名原图。访客仍能保存浏览器已接收的图片，因此该方案保护的是 Drive 源地址和凭据，不是禁止图片下载。

### 公开媒体访问控制

- 图片与视频使用不同用途的 HMAC 签名；签名绑定资源文件 ID 和到期时间，不能跨媒体类型复用。
- 签名 URL 过期、篡改或附加未预期查询参数时会被拒绝。
- 公开媒体接口只查询已发布资源，并按访客 IP 使用固定窗口限制每分钟最多 300 次缩略图及原始媒体请求。
- 站点位于 Cloudflare 代理后时，服务端通过 `CF-Connecting-IP` 识别访客。生产环境应在源站防火墙限制为仅允许 Cloudflare 回源，避免客户端绕过边缘伪造该请求头。

### 公开视频

- 公开资源 API 为视频生成 HMAC 签名 URL，有效期为 4 小时。
- 签名绑定资源文件 ID 和到期时间；过期、篡改或附加未预期查询参数的请求会被拒绝。
- 视频继续使用 HTTP Range 代理，Google Drive 文件 ID 和 OAuth 凭据不会暴露给浏览器。
- 前端隐藏浏览器原生下载控件，但这只是降低普通访客误操作的 UI 措施。

**重要限制：当前视频仍然是原始 MP4 的 Range 流。持有有效签名 URL 的访客仍然可以通过开发者工具、命令行或媒体下载器保存视频。签名 URL 不是 DRM，也不是防下载方案。**

### 搜索引擎与爬虫

- `robots.txt` 返回 `User-agent: * / Disallow: /`，拒绝所有遵守 robots 协议的爬虫。
- `sitemap.xml` 返回 410 Gone，不再公开资源 URL 列表。
- 全站响应添加 `X-Robots-Tag: noindex, nofollow, noarchive, nosnippet, noimageindex`。
- 这些响应头和 robots 规则是爬虫约定，不会阻止故意忽略规则的客户端。

## Cloudflare 配置

`hcsi.cc` Zone 同时承载多个子域名（包括 `mp.hcsi.cc`、`tgb.hcsi.cc`、`stock.hcsi.cc`、`cpa.hcsi.cc`、`cuk.hcsi.cc`）。因此，MediaHub 的反爬规则必须按 Host 限定，不要开启会影响整个 Zone 的全站 Bot Fight Mode、AI Crawl Control 或全局 robots 托管。

域名迁移时，需要把现有 WAF 自定义规则集 **MediaHub scoped anti-scraping** 中的 Host 条件从旧域名 `media.hcsi.cc` 改为新域名 `mp.hcsi.cc`。迁移完成后，规则应匹配：

```text
http.host eq "mp.hcsi.cc"
```

规则行为：

1. 对常见 AI 爬虫和内容采集器的 User-Agent 直接 Block，例如 GPTBot、ChatGPT-User、OAI-SearchBot、ClaudeBot、Google-Extended、Bytespider、CCBot、PerplexityBot、Meta-ExternalAgent、Amazonbot、Applebot-Extended、Cohere、Diffbot 和 Common Crawl。
2. 对通用爬虫、脚本客户端、无 User-Agent 请求及常见自动化工具 User-Agent 发起 Managed Challenge。

规则采用 Free 计划可用的 `contains` 条件；没有使用仅 Business / WAF Advanced 才支持的正则 `matches` 运算符。

### Cloudflare 规则的边界

- User-Agent 可以伪造。使用正常 Chrome User-Agent 的自动化脚本可能绕过基于 User-Agent 的规则。
- Managed Challenge 可以增加自动化成本，但不能保证所有自动化浏览器都会被识别。
- robots.txt 不具有强制执行能力。
- Cloudflare 规则只作用于 `mp.hcsi.cc`，不应影响其他子域名。
- 不要把全 Zone 的 Bot Fight Mode 当作 MediaHub 专属设置。

## 下一阶段：视频 HLS

如果希望访客正常播放、但不再直接拿到原始 MP4，应将公开视频改为 HLS：

### 方案 1：Cloudflare Stream

- 上传视频并由 Cloudflare 自动转码为 HLS/DASH。
- 每条视频启用 Require Signed URLs。
- 播放时由 MediaHub 后端签发短时效 token。
- 设置 Allowed Origins 为 `mp.hcsi.cc`。
- 不启用 MP4 下载。

Cloudflare Stream 按存储分钟数和交付分钟数计费；迁移前应先统计视频总时长和预计播放量。

### 方案 2：FFmpeg + Cloudflare R2

- 后台异步从 Google Drive 拉取原视频。
- 使用 FFmpeg 转码并切分为 HLS。
- HLS 清单和分片写入 R2，通过 Cloudflare CDN 交付。
- 后端签发短时效播放授权，限制非公开资源。

这套方案的存储费用通常更容易控制，但需要维护转码队列、失败重试、R2 对象生命周期和视频更新清理；当前 2 核 / 2 GB 服务器不适合在高并发访问时同步实时转码。

无论使用哪种 HLS 方案，都无法绝对阻止访客录屏或保存播放分片。目标是避免公开原始 MP4 地址、限制长期链接传播并提高批量下载成本。
