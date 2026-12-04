package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func frontendRequest(h http.Handler, method, target string, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" { r.Header.Set("Content-Type", "application/json") }
	if cookie != nil { r.AddCookie(cookie) }
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestFrontendRoutes(t *testing.T) {
	a := &App{mux: http.NewServeMux()}
	a.routes()
	h := a.Handler()
	for _, target := range []string{"/", "/search?q=mountain", "/age-check", "/age-check?redirect=%2Fsearch", "/admin", "/admin/"} {
		t.Run(target, func(t *testing.T) {
			w := frontendRequest(h, "GET", target, "", nil)
			if w.Code != 200 || !strings.Contains(w.Body.String(), `id="app"`) || !strings.Contains(w.Body.String(), `/assets/`) || strings.Contains(w.Body.String(), "{{PAGE_") {
				t.Fatalf("invalid Vue page: %d %s", w.Code, w.Body.String())
			}
			if strings.Contains(w.Header().Get("Cache-Control"), "immutable") || w.Header().Get("Content-Security-Policy") == "" {
				t.Fatalf("invalid HTML headers: %v", w.Header())
			}
		})
	}
	for _, method := range []string{"GET", "HEAD"} {
		for _, target := range []string{"/videos", "/photos"} {
			w := frontendRequest(h, method, target+"?q=mountain&category=test", "", nil)
			if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != "/search?q=mountain&category=test" {
				t.Fatalf("%s %s: expected unified catalog redirect, got %d %q", method, target, w.Code, w.Header().Get("Location"))
			}
		}
	}
	w := frontendRequest(h, "GET", "/age-check", "", nil)
	if !strings.Contains(w.Body.String(), "年龄访问确认") { t.Fatal("age-check page title missing") }
	w = frontendRequest(h, "GET", "/admin", "", nil)
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") || w.Header().Get("X-Robots-Tag") != "noindex" { t.Fatal("admin page cache or indexing policy incorrect") }
	for _, target := range []string{"/assets/missing.js", "/api/missing", "/api/admin/unknown", "/unknown", "/admin/unknown", "/styles.css", "/app.js", "/schema.sql", "/assets/", "/web/dist/index.html"} {
		w := frontendRequest(h, "GET", target, "", nil)
		if w.Code != 404 || strings.Contains(w.Body.String(), `id="app"`) { t.Errorf("%s: expected 404, got %d", target, w.Code) }
	}
	w = frontendRequest(h, "GET", "/api/admin/me", "", nil)
	if w.Code != 401 || !strings.Contains(w.Header().Get("Content-Type"), "application/json") { t.Fatal("admin API authentication not preserved") }
	w = frontendRequest(h, "HEAD", "/", "", nil)
	if w.Code != 200 || w.Body.Len() != 0 { t.Fatal("HEAD HTML invalid") }
	w = frontendRequest(h, "GET", "/robots.txt", "", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Disallow: /\n") || strings.Contains(w.Body.String(), "Allow: /") {
		t.Fatal("robots policy must disallow all crawlers")
	}
	if w.Header().Get("X-Robots-Tag") != "noindex, nofollow, noarchive, nosnippet, noimageindex" {
		t.Fatal("robots response indexing policy invalid")
	}
	w = frontendRequest(h, "GET", "/sitemap.xml", "", nil)
	if w.Code != http.StatusGone || w.Header().Get("X-Robots-Tag") == "" {
		t.Fatal("sitemap discovery must be disabled")
	}
}

func TestEmbeddedViteAssets(t *testing.T) {
	a := &App{mux:http.NewServeMux()}
	a.routes()
	h := a.Handler()
	index := frontendRequest(h, "GET", "/", "", nil).Body.String()
	links := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`).FindAllStringSubmatch(index, -1)
	if len(links) < 2 { t.Fatalf("missing JS/CSS in generated HTML: %s", index) }
	for _, link := range links {
		target := link[1]
		w := frontendRequest(h, "GET", target, "", nil)
		if w.Code != 200 || w.Body.Len()==0 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") { t.Fatalf("invalid asset %s: %d", target, w.Code) }
		kind := w.Header().Get("Content-Type")
		if strings.HasSuffix(target,".js") && !strings.Contains(kind,"javascript") { t.Fatalf("invalid JS MIME: %s",kind) }
		if strings.HasSuffix(target,".css") && !strings.Contains(kind,"text/css") { t.Fatalf("invalid CSS MIME: %s",kind) }
		r := httptest.NewRequest("GET",target,nil)
		r.Header.Set("If-None-Match",w.Header().Get("ETag"))
		cached := httptest.NewRecorder();h.ServeHTTP(cached,r)
		if cached.Code != http.StatusNotModified { t.Fatalf("ETag validation failed: %d",cached.Code) }
	}
	// Self-hosted fonts are referenced from the hashed CSS and must be served as immutable font/woff2.
	cssLink := regexp.MustCompile(`href="(/assets/[^"]+\.css)"`).FindStringSubmatch(index)
	if cssLink == nil { t.Fatal("missing CSS link") }
	css := frontendRequest(h, "GET", cssLink[1], "", nil).Body.String()
	fonts := regexp.MustCompile(`url\((/assets/[^)]+\.woff2)\)`).FindAllStringSubmatch(css, -1)
	if len(fonts) == 0 { t.Fatal("no self-hosted woff2 fonts referenced by CSS") }
	for _, font := range fonts {
		w := frontendRequest(h, "GET", font[1], "", nil)
		if w.Code != 200 || w.Header().Get("Content-Type") != "font/woff2" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatalf("invalid font asset %s: %d %q", font[1], w.Code, w.Header().Get("Content-Type"))
		}
	}
	for _, asset := range []string{"/favicon.svg", "/mp-logo.webp", "/mp-icon.webp", "/mp-symbol.webp", "/mp-symbol-transparent.webp", "/18-plus.svg"} {
		w := frontendRequest(h, "GET", asset, "", nil)
		wantType := "image/svg+xml"
		if strings.HasSuffix(asset, ".webp") {
			wantType = "image/webp"
		}
		if w.Code != 200 || w.Body.Len() == 0 || !strings.Contains(w.Header().Get("Content-Type"), wantType) {
			t.Fatalf("brand asset unavailable: %s (%d)", asset, w.Code)
		}
		if strings.HasSuffix(asset, ".webp") {
			// The approved brand images must contain an extended WebP alpha channel.
			b := w.Body.Bytes()
			if len(b) < 30 || string(b[:4]) != "RIFF" || string(b[8:16]) != "WEBPVP8X" || b[20]&0x10 == 0 {
				t.Fatalf("brand asset has no WebP alpha flag: %s", asset)
			}
		}
		if !strings.Contains(w.Header().Get("Cache-Control"), "max-age=300") {
			t.Fatalf("brand asset cache policy incorrect: %s: %s", asset, w.Header().Get("Cache-Control"))
		}
	}
}

func TestFrontendMetadataEscape(t *testing.T) {
	value := renderFrontendHTML([]byte(`<title>{{PAGE_TITLE}}</title><meta content="{{PAGE_DESCRIPTION}}">`),`<script>"x"</script>{{PAGE_DESCRIPTION}}`,`" & <bad>`)
	if strings.Contains(value,"<script>") || strings.Contains(value,"<bad>") || !strings.Contains(value,"&lt;script&gt;") || !strings.Contains(value,"{{PAGE_DESCRIPTION}}") || !strings.Contains(value,"&amp;") {
		t.Fatalf("unsafe or recursive substitution: %s",value)
	}
}

func responseJSON(t *testing.T, w *httptest.ResponseRecorder, target any) {
	t.Helper()
	if w.Code != http.StatusOK { t.Fatalf("HTTP %d: %s",w.Code,w.Body.String()) }
	if err := json.Unmarshal(w.Body.Bytes(),target); err != nil { t.Fatal(err) }
}

func TestFrontendHeadTags(t *testing.T) {
	a := &App{mux: http.NewServeMux()}
	a.routes()
	h := a.Handler()
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "mp.hcsi.cc"
	r.Header.Set("CF-Connecting-IP", "203.0.113.7")
	r.Header.Set("CF-Ray", "abc-LAX")
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	body := w.Body.String()
	for _, want := range []string{`property="og:image" content="https://mp.hcsi.cc/mp-symbol.webp"`, `property="og:locale" content="zh_CN"`, `href="/favicon.svg"`, `<html lang="zh-CN">`, "<title>MP 18+ — 成人媒体</title>"} {
		if !strings.Contains(body, want) { t.Errorf("missing %q in head", want) }
	}
	if strings.Contains(body, "{{PAGE_") { t.Fatal("unreplaced placeholder") }
	if w.Header().Get("X-Robots-Tag") == "" { t.Fatal("noindex header must stay") }
}
