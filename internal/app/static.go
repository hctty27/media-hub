package app

import (
	"encoding/xml"
	"html"
	"net/http"
	"strings"
	"time"
)

// The frontend is embedded in the Go binary so the deployment is a single app container.
func (a *App) spa(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/")
	if path == "app.js" || path == "styles.css" || path == "favicon.svg" {
		content, err := embedded.ReadFile("web/" + path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch path {
		case "app.js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case "styles.css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case "favicon.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(content)
		return
	}
	if strings.Contains(path, ".") && path != "" {
		http.NotFound(w, r)
		return
	}
	content, err := embedded.ReadFile("web/index.html")
	if err != nil {
		http.Error(w, "frontend unavailable", http.StatusInternalServerError)
		return
	}
	title := "FRAME — A place for visual discovery"
	description := "精选图片、视频与视觉合集。发现值得观看和收藏的内容。"
	if strings.HasPrefix(r.URL.Path, "/resources/") {
		slug := strings.TrimPrefix(r.URL.Path, "/resources/")
		var dbTitle, dbDescription string
		if err := a.db.QueryRow(r.Context(),
			`SELECT title, description FROM resources WHERE slug=$1 AND published=true`, slug,
		).Scan(&dbTitle, &dbDescription); err == nil {
			title = dbTitle + " — FRAME"
			if dbDescription != "" {
				description = dbDescription
			}
		}
	}
	htmlContent := string(content)
	htmlContent = strings.ReplaceAll(htmlContent, "{{PAGE_TITLE}}", html.EscapeString(title))
	htmlContent = strings.ReplaceAll(htmlContent, "{{PAGE_DESCRIPTION}}", html.EscapeString(description))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(htmlContent))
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
		result.URLs = append(result.URLs, urlEntry{Loc: base + "/resources/" + slug, LastMod: updatedAt.UTC().Format(time.RFC3339)})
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
