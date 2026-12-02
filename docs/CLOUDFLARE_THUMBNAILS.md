# Cloudflare 公开缩略图缓存

## 安全边界

仅缓存已发布资源的独立 URL `/api/public/thumbnails/{resource}/{asset}`，不带查询参数。后端在回源时检查资源公开状态及归属，返回经大小和 MIME 校验的 Drive 缩略图，绝不回退原图。缺少缩略图时返回 no-store 404；原图、视频 Range、管理接口保持独立，不进入本规则。默认关闭 CDN 缓存，已有部署无需修改配置。

## 启用

1. 在 Cloudflare 创建只限目标 zone 的 **Cache Purge** API Token。不要把 token 写入仓库或聊天。公开域名由 Go 服务从经过验证的 Cloudflare HTTPS 请求自动识别，不再需要 PUBLIC_BASE_URL。将 Zone ID 及 token 写入服务器私有 `.env`：

```dotenv
CLOUDFLARE_ZONE_ID=YOUR_ZONE_ID
CLOUDFLARE_CACHE_PURGE_TOKEN=YOUR_ZONE_SCOPED_TOKEN
```

2. Cloudflare → Caching → Cache Rules。添加规则，使用表达式：

```text
(http.host eq "mp.hcsi.cc" and starts_with(http.request.uri.path, "/api/public/thumbnails/") and http.request.uri.query eq "")
```

设置 Cache eligibility 为 Eligible for cache；Edge TTL 尊重源站 Cache-Control，Browser TTL 选 Respect Existing Headers。不要使用 Ignore cache-control 或强制缓存错误状态，不要忽略查询参数或自定义 cache key。检查其他规则不会覆盖该规则。不要设置 stale-if-error 或强制 Always Online 以继续提供撤销后的资源。

3. 发布并更新容器后，取公开资源 API 的 cover_url，从同一 Cloudflare 节点重复 GET 并检查响应头：

```bash
URL='https://mp.hcsi.cc/api/public/thumbnails/RESOURCE_UUID/ASSET_UUID'
for i in 1 2 3; do
  curl -sS -D - -o /dev/null "$URL" | grep -Ei '^(HTTP/|cf-cache-status:|age:|cache-control:)'
done
```

期望真实缩略图 HTTP 200，首次 MISS 后出现 HIT（若被逐出或节点不同，可能仍 MISS）；只用 GET 验证。确认后台、原图、未公开缩略图不命中此规则，取消发布后原 URL 返回 404。

## 更新与撤销

采用资源分组的稳定 URL，Go 内存缩略图缓存仍使用 Drive 文件版本。取消公开后按资源前缀调用 Cloudflare Purge API；Drive 同步完成（包括部分失败）及授权变更后清理该站点缩略图前缀。失败会写日志，取消公开保存及断开授权返回告警。可在 Cloudflare 手动按前缀清理，例如 `mp.hcsi.cc/api/public/thumbnails/`。边缘 TTL 5 分钟，浏览器每次复用时重验证。Purge 与在途请求存在竞争，且缓存清理可能受网络和限流影响；不能保证零延迟撤销，更无法收回用户已保存的内容。对必须即时撤销的媒体保持 CDN 关闭。上线前必须实测边缘 TTL 和撤销行为，确认规则没有强制覆盖 no-store；如不符合，禁用规则、清理缩略图前缀并移除两个配置项。

参考：[Cache Rules](https://developers.cloudflare.com/cache/how-to/cache-rules/)、[Origin Cache Control](https://developers.cloudflare.com/cache/concepts/cache-control/)、[Purge by prefix](https://developers.cloudflare.com/cache/how-to/purge-cache/purge_by_prefix/)。
