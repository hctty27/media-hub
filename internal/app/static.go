package app

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const frontendTitle = "MP 18+ — 成人媒体"
const frontendDescription = "MP 18+ 是一个面向成年用户的私密媒体平台，提供图片与视频内容的发现和浏览体验。尊重隐私、授权与内容安全。"

func renderFrontendHTML(content []byte, title, description string) string {
	return strings.NewReplacer(
		"{{PAGE_TITLE}}", html.EscapeString(title),
		"{{PAGE_DESCRIPTION}}", html.EscapeString(description),
	).Replace(string(content))
}

// Only expose Vite-generated assets and the explicit public brand assets; never expose
// embedded schema, source files or an HTML fallback for missing assets.
func isPublicBrandAsset(name string) bool {
	switch name {
	case "favicon.svg", "mp-logo.webp", "mp-icon.webp", "mp-symbol.webp", "mp-symbol-transparent.webp", "18-plus.svg":
		return true
	default:
		return false
	}
}
func (a *App) frontendAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if !fs.ValidPath(name) || (!isPublicBrandAsset(name) && !strings.HasPrefix(name, "assets/")) {
		http.NotFound(w, r)
		return
	}
	content, err := embedded.ReadFile("web/dist/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch path.Ext(name) {
	case ".js", ".mjs":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".woff2":
		w.Header().Set("Content-Type", "font/woff2")
	default:
		if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
	}
	if isPublicBrandAsset(name) {
		w.Header().Set("Cache-Control", "public, max-age=300")
	} else {
		// Vite emits content-hashed filenames into assets/.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	w.Header().Set("ETag", fmt.Sprintf("\"%x\"", sha256.Sum256(content)))
	http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
}

// Legacy catalog URLs retain bookmarks and search parameters without rendering a separate page.
func (a *App) legacyCatalogRedirect(w http.ResponseWriter, r *http.Request) {
	target := &url.URL{Path: "/search", RawQuery: r.URL.RawQuery}
	w.Header().Set("Cache-Control", "no-cache")
	http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
}

func (a *App) spa(w http.ResponseWriter, r *http.Request) {
	content, err := embedded.ReadFile("web/dist/index.html")
	if err != nil {
		http.Error(w, "frontend unavailable", http.StatusInternalServerError)
		return
	}
	title, description := frontendTitle, frontendDescription
	status := http.StatusOK
	switch r.URL.Path {
	case "/search":
		title = "搜索内容 — MP 18+"
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex")
	case "/age-check":
		title = "年龄访问确认 — MP 18+"
	case "/admin", "/admin/":
		title = "管理后台 — MP 18+"
		w.Header().Set("X-Robots-Tag", "noindex")
	}
	if slug := r.PathValue("slug"); slug != "" {
		var dbTitle, dbDescription string
		err := a.db.QueryRow(r.Context(),
			`SELECT title, description FROM resources WHERE slug=$1 AND published=true`, slug,
		).Scan(&dbTitle, &dbDescription)
		switch {
		case err == nil:
			title = dbTitle + " — MP 18+"
			if dbDescription != "" {
				description = dbDescription
			}
		case errors.Is(err, pgx.ErrNoRows):
			status = http.StatusNotFound
			title = "资源不存在 — MP 18+"
			w.Header().Set("X-Robots-Tag", "noindex")
		default:
			http.Error(w, "resource temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if r.URL.Path == "/admin" || r.URL.Path == "/admin/" {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		page := renderFrontendHTML(content, title, description)
		// Origin comes from the validated Host/Cloudflare headers only (see publicOrigin); empty means a relative URL.
		page = strings.ReplaceAll(page, "{{PAGE_ORIGIN}}", html.EscapeString(a.baseURL(r)))
		_, _ = w.Write([]byte(page))
	}
}

func (a *App) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex")
	_, _ = w.Write([]byte("User-agent: *\nDisallow: /\n"))
}

// The public site intentionally opts out of search-engine discovery.
func (a *App) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	w.WriteHeader(http.StatusGone)
}

func (a *App) baseURL(r *http.Request) string {
	origin, err := publicOrigin(r)
	if err != nil {
		return ""
	}
	return origin
}

func (a *App) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet, noimageindex")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			if !a.checkOrigin(r) {
				writeError(w, http.StatusForbidden, "cross-origin request rejected")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
