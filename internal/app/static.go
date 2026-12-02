package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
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

const frontendTitle = "FRAME — A place for visual discovery"
const frontendDescription = "精选图片、视频与视觉合集。发现值得观看和收藏的内容。"

func renderFrontendHTML(content []byte, title, description string) string {
	return strings.NewReplacer(
		"{{PAGE_TITLE}}", html.EscapeString(title),
		"{{PAGE_DESCRIPTION}}", html.EscapeString(description),
	).Replace(string(content))
}

// Only expose Vite's generated assets and the public favicon, never the
// embedded schema, source files or an HTML fallback for missing assets.
func (a *App) frontendAsset(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if !fs.ValidPath(name) || (name != "favicon.svg" && !strings.HasPrefix(name, "assets/")) {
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
	default:
		if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
	}
	if name == "favicon.svg" {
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
		title = "搜索 — FRAME"
		w.Header().Set("X-Robots-Tag", "noindex")
	case "/admin", "/admin/":
		title = "管理后台 — FRAME"
		w.Header().Set("X-Robots-Tag", "noindex")
	}
	if slug := r.PathValue("slug"); slug != "" {
		var dbTitle, dbDescription string
		err := a.db.QueryRow(r.Context(),
			`SELECT title, description FROM resources WHERE slug=$1 AND published=true`, slug,
		).Scan(&dbTitle, &dbDescription)
		switch {
		case err == nil:
			title = dbTitle + " — FRAME"
			if dbDescription != "" {
				description = dbDescription
			}
		case errors.Is(err, pgx.ErrNoRows):
			status = http.StatusNotFound
			title = "资源不存在 — FRAME"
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
		_, _ = w.Write([]byte(renderFrontendHTML(content, title, description)))
	}
}

func (a *App) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("User-agent: *\nAllow: /\nDisallow: /admin\nSitemap: " + a.baseURL(r) + "/sitemap.xml\n"))
}

func (a *App) sitemap(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT slug, updated_at FROM resources WHERE published=true ORDER BY updated_at DESC LIMIT 50000`)
	if err != nil {
		http.Error(w, "sitemap unavailable", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	type urlEntry struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	}
	type urlSet struct {
		XMLName xml.Name   `xml:"urlset"`
		XMLNS   string     `xml:"xmlns,attr"`
		URLs    []urlEntry `xml:"url"`
	}
	result := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	base := a.baseURL(r)
	result.URLs = append(result.URLs, urlEntry{Loc: base + "/"})
	for rows.Next() {
		var slug string
		var updatedAt time.Time
		if err := rows.Scan(&slug, &updatedAt); err != nil {
			continue
		}
		result.URLs = append(result.URLs, urlEntry{Loc: base + "/resources/" + url.PathEscape(slug), LastMod: updatedAt.UTC().Format(time.RFC3339)})
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_ = xml.NewEncoder(w).Encode(result)
}

func (a *App) baseURL(r *http.Request) string {
	if a.cfg.PublicBaseURL != "" {
		return a.cfg.PublicBaseURL
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (a *App) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
