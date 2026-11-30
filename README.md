# Media Hub

面向公众的图片 / 视频资源网站。前台公开浏览，后台由管理员登录管理；原始媒体保存在 Google Drive，网站通过服务端只读代理提供图片和支持 HTTP Range 的视频播放。

## 技术方案

- Go 单体后端 + PostgreSQL
- 原生 HTML / CSS / JavaScript 响应式前端
- Google Drive OAuth 只读授权
- AES-256-GCM 加密保存 OAuth Refresh Token
- Docker Compose 部署
- GitHub Actions CI + 手动 GHCR Release

## 功能范围

- 首页、分类、搜索、图片列表、视频列表、资源详情页
- 一条资源支持多张图片、多段视频和图文混合
- 管理员登录、Drive 连接、手动同步
- 资源标题、描述、分类、公开状态和首页精选管理
- 原图代理、视频 Range 流式播放、robots.txt 和 sitemap.xml
- 新同步资源默认不公开，必须由管理员显式发布

## 完整源码

完整的 24 文件源码包已在创建本仓库的 ChatGPT 对话中生成，文件名为 `media-hub-source.zip`。下载并解压后，在项目根目录的 PowerShell 中执行：

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\push-to-github.ps1 -RepoPath 'D:\Dev\media-hub-github'
```

脚本会克隆本仓库、复制源码、提交并推送到 `main`。需要本机安装 Git for Windows，并已登录 GitHub。推送完成后，本 README 会被完整项目文档替换。

## 安全注意事项

- 不要提交 `.env`、Google OAuth Client Secret、数据库密码、加密密钥或数据库备份。
- `APP_ENCRYPTION_KEY` 必须和 PostgreSQL 备份一起保存。
- 公开发布的资源任何人都能查看，只选择允许公开的媒体。
- Google OAuth 使用 `drive.readonly`；面向外部用户时可能需要完成 Google OAuth 应用验证。
