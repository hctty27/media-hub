package app

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql web/dist
var embedded embed.FS

type SyncState struct {
	Running    bool      `json:"running"`
	StartedAt  time.Time `json:"started_at,omitempty"`
	FinishedAt time.Time `json:"finished_at,omitempty"`
	LastError  string    `json:"last_error,omitempty"`
	Resources  int       `json:"resources"`
	Assets     int       `json:"assets"`
}

type App struct {
	cfg           Config
	db            *pgxpool.Pool
	mux           *http.ServeMux
	syncMu        sync.RWMutex
	syncState     SyncState
	driveMu       sync.Mutex
	driveHTTP     *http.Client
	driveGeneration uint64
	perf          performanceStats
	thumbs        thumbnailCache
	thumbnailSlots chan struct{}
	mediaRateMu    sync.Mutex
	mediaRate      map[string]mediaRateLimitWindow
	loginMu       sync.Mutex
	loginAttempts map[string][]time.Time
}

func New(ctx context.Context, cfg Config) (*App, error) {
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	schema, err := embedded.ReadFile("schema.sql")
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("read schema: %w", err)
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	a := &App{
		cfg:            cfg,
		db:             pool,
		mux:            http.NewServeMux(),
		loginAttempts:  make(map[string][]time.Time),
		thumbnailSlots: make(chan struct{}, 4),
		mediaRate:      make(map[string]mediaRateLimitWindow),
	}
	a.routes()
	return a, nil
}

func (a *App) Close() {
	if a.db != nil {
		a.db.Close()
	}
}

func (a *App) Handler() http.Handler {
	return a.securityHeaders(a.mux)
}

func (a *App) routes() {
	a.mux.HandleFunc("GET /api/health", a.health)
	a.mux.HandleFunc("GET /api/public/categories", a.publicCategories)
	a.mux.HandleFunc("GET /api/public/category-tree", a.publicTaxonomyList)
	a.mux.Handle("GET /api/admin/category-tree", a.requireAdmin(http.HandlerFunc(a.adminTaxonomyList)))
	a.mux.Handle("POST /api/admin/category-tree", a.requireAdmin(http.HandlerFunc(a.adminTaxonomyCreate)))
	a.mux.Handle("PATCH /api/admin/category-tree/{id}", a.requireAdmin(http.HandlerFunc(a.adminTaxonomyUpdate)))
	a.mux.Handle("DELETE /api/admin/category-tree/{id}", a.requireAdmin(http.HandlerFunc(a.adminTaxonomyDelete)))
	a.mux.Handle("GET /api/admin/resources/{id}/categories", a.requireAdmin(http.HandlerFunc(a.adminResourceTaxonomy)))
	a.mux.Handle("PUT /api/admin/resources/{id}/categories", a.requireAdmin(http.HandlerFunc(a.adminSetResourceTaxonomy)))
	a.mux.HandleFunc("GET /api/public/resources", a.publicResources)
	a.mux.HandleFunc("GET /api/public/resources/{slug}", a.publicResource)
	a.mux.HandleFunc("GET /api/public/assets/{id}/content", a.publicAssetContent)
	a.mux.HandleFunc("GET /api/public/thumbnails/{resource}/{id}", a.publicThumbnail)

	a.mux.HandleFunc("POST /api/admin/login", a.adminLogin)
	a.mux.Handle("POST /api/admin/logout", a.requireAdmin(http.HandlerFunc(a.adminLogout)))
	a.mux.Handle("GET /api/admin/me", a.requireAdmin(http.HandlerFunc(a.adminMe)))
	a.mux.Handle("GET /api/admin/resources", a.requireAdmin(http.HandlerFunc(a.adminResources)))
	a.mux.Handle("GET /api/admin/resources/{id}", a.requireAdmin(http.HandlerFunc(a.adminResourceDetail)))
	a.mux.Handle("PATCH /api/admin/resources/{id}", a.requireAdmin(http.HandlerFunc(a.adminUpdateResource)))
	a.mux.Handle("GET /api/admin/categories", a.requireAdmin(http.HandlerFunc(a.adminCategories)))
	a.mux.Handle("PATCH /api/admin/categories/{name}", a.requireAdmin(http.HandlerFunc(a.adminRenameCategory)))
	a.mux.Handle("PATCH /api/admin/resources/batch", a.requireAdmin(http.HandlerFunc(a.adminBatchResources)))
	a.mux.Handle("GET /api/admin/performance", a.requireAdmin(http.HandlerFunc(a.adminPerformance)))
	a.mux.Handle("GET /api/admin/drive/status", a.requireAdmin(http.HandlerFunc(a.adminDriveStatus)))
	a.mux.Handle("GET /api/admin/drive/connect", a.requireAdmin(http.HandlerFunc(a.adminDriveConnect)))
	a.mux.Handle("GET /api/admin/drive/callback", a.requireAdmin(http.HandlerFunc(a.adminDriveCallback)))
	a.mux.Handle("POST /api/admin/drive/disconnect", a.requireAdmin(http.HandlerFunc(a.adminDriveDisconnect)))
	a.mux.Handle("POST /api/admin/settings/root-folder", a.requireAdmin(http.HandlerFunc(a.adminSetRootFolder)))
	a.mux.Handle("POST /api/admin/sync", a.requireAdmin(http.HandlerFunc(a.adminStartSync)))
	a.mux.Handle("GET /api/admin/sync/status", a.requireAdmin(http.HandlerFunc(a.adminSyncStatus)))
	a.mux.Handle("GET /api/admin/assets/{id}/content", a.requireAdmin(http.HandlerFunc(a.adminAssetContent)))

	a.mux.HandleFunc("GET /sitemap.xml", a.sitemap)
	a.mux.HandleFunc("GET /robots.txt", a.robots)
	a.mux.HandleFunc("GET /{$}", a.spa)
	a.mux.HandleFunc("GET /search", a.spa)
	a.mux.HandleFunc("GET /age-check", a.spa)
	a.mux.HandleFunc("GET /favicon.svg", a.frontendAsset)
	a.mux.HandleFunc("GET /mp-logo.webp", a.frontendAsset)
	a.mux.HandleFunc("GET /mp-icon.webp", a.frontendAsset)
	a.mux.HandleFunc("GET /mp-symbol.webp", a.frontendAsset)
	a.mux.HandleFunc("GET /mp-symbol-transparent.webp", a.frontendAsset)
	a.mux.HandleFunc("GET /18-plus.svg", a.frontendAsset)
	a.mux.HandleFunc("GET /assets/{file...}", a.frontendAsset)
	a.mux.HandleFunc("GET /admin", a.spa)
	a.mux.HandleFunc("GET /admin/{$}", a.spa)
	a.mux.HandleFunc("GET /videos", a.legacyCatalogRedirect)
	a.mux.HandleFunc("GET /photos", a.legacyCatalogRedirect)
	a.mux.HandleFunc("GET /resources/{slug}", a.spa)
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.db.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"service": "media-hub", "status": "ok"})
}
