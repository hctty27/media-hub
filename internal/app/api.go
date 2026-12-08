package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"github.com/jackc/pgx/v5"
)

type ResourceCard struct {
	ID          string    `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	CategoryIDs []int64 `json:"category_ids"`
	CategoryNames []string `json:"category_names"`
	Featured    bool      `json:"featured"`
	Published   bool      `json:"published,omitempty"`
	Views       int64     `json:"views"`
	CreatedAt   time.Time `json:"created_at"`
	CoverURL    string    `json:"cover_url,omitempty"`
	AssetCount  int       `json:"asset_count"`
	ImageCount  int       `json:"image_count"`
	VideoCount  int       `json:"video_count"`
}

type AssetDTO struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	Width        int64  `json:"width"`
	Height       int64  `json:"height"`
	DurationMS   int64  `json:"duration_ms"`
	ThumbnailURL string `json:"thumbnail_url,omitempty"`
	ContentURL   string `json:"content_url"`
}

type ResourceDetail struct {
	ResourceCard
	Assets []AssetDTO `json:"assets"`
	Tags   []string   `json:"tags"`
}

func (a *App) publicCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query(r.Context(), `SELECT DISTINCT name FROM (
		SELECT c.name FROM resource_categories rc JOIN resources r ON r.id=rc.resource_id
		JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id
		WHERE r.published AND c.enabled AND p.enabled
		UNION ALL SELECT '未分类' FROM resources r WHERE r.published AND NOT EXISTS (
			SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id
			JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled)
	) names ORDER BY name`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load categories")
		return
	}
	defer rows.Close()
	categories := make([]string, 0)
	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err == nil {
			categories = append(categories, category)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": categories})
}

// Legacy single-name response is only a projection of the current category tree.
func legacyCategoryName(names []string) string {
	if len(names)==0 { return "未分类" }
	return names[0]
}

func taxonomyFilterID(r *http.Request) (int64, bool) {
	raw := r.URL.Query().Get("category_id")
	if raw == "" { return 0,true }
	id,err:=strconv.ParseInt(raw,10,64)
	return id,err==nil && id>=-1
}

func (a *App) publicResources(w http.ResponseWriter, r *http.Request) {
	categoryID, valid := taxonomyFilterID(r)
	if !valid { writeError(w,400,"invalid category filter"); return }
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	sort := r.URL.Query().Get("sort")
	order := "r.created_at DESC"
	switch sort {
	case "popular":
		order = "r.views DESC, r.created_at DESC"
	case "oldest":
		order = "r.created_at ASC"
	case "title":
		order = "r.title ASC"
	}
	limit := 24
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := fmt.Sscanf(raw, "%d", &limit); err != nil || n != 1 || limit < 1 || limit > 100 {
			limit = 24
		}
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		_, _ = fmt.Sscanf(raw, "%d", &offset)
		if offset < 0 || offset > 100000 {
			offset = 0
		}
	}
	kind := r.URL.Query().Get("kind")
	if kind != "image" && kind != "video" { kind = "" }
	featuredOnly := r.URL.Query().Get("featured") == "true"
	sql := fmt.Sprintf(`
		SELECT %s
		FROM resources r %s
		WHERE r.published=true
		  AND ($1='' OR ($1='未分类' AND NOT EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.name=$1 OR p.name=$1)))
		  AND ($2='' OR r.title ILIKE '%%'||$2||'%%' OR r.description ILIKE '%%'||$2||'%%' OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.name ILIKE '%%'||$2||'%%' OR p.name ILIKE '%%'||$2||'%%')))
		  AND ($5='' OR EXISTS (SELECT 1 FROM assets a WHERE a.resource_id=r.id AND a.mime_type LIKE $5||'/%%'))
		  AND (NOT $6::boolean OR r.featured)
		  AND ($7::bigint=0 OR ($7=-1 AND NOT EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.id=$7 OR p.id=$7)))
		ORDER BY %s, r.id
		LIMIT $3 OFFSET $4
	`, resourceSelectColumns+publicCategoryColumns, resourceStatsJoin, order)
	rows, err := a.db.Query(r.Context(), sql, category, query, limit, offset, kind, featuredOnly, categoryID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load resources")
		return
	}
	defer rows.Close()
	items := make([]ResourceCard, 0)
	for rows.Next() {
		item, err := scanResourceCard(rows)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not read resources")
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil { writeError(w, http.StatusInternalServerError, "could not read resources"); return }
	rows.Close()
	var total int
	if err := a.db.QueryRow(r.Context(), `
		SELECT COUNT(*) FROM resources r
		WHERE published=true AND ($1='' OR ($1='未分类' AND NOT EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.name=$1 OR p.name=$1)))
		  AND ($2='' OR title ILIKE '%%'||$2||'%%' OR description ILIKE '%%'||$2||'%%' OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.name ILIKE '%%'||$2||'%%' OR p.name ILIKE '%%'||$2||'%%')))
	  AND ($3='' OR EXISTS (SELECT 1 FROM assets a WHERE a.resource_id=r.id AND a.mime_type LIKE $3||'/%'))
	  AND (NOT $4::boolean OR featured)
	  AND ($5::bigint=0 OR ($5=-1 AND NOT EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled AND (c.id=$5 OR p.id=$5)))
	`, category, query, kind, featuredOnly, categoryID).Scan(&total); err != nil { writeError(w, http.StatusInternalServerError, "could not count resources"); return }
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit": limit, "offset": offset})
}

const resourceSelectColumns = `
	r.id::text, r.slug, r.title, r.description, '未分类'::text, r.featured, r.views, r.created_at,
	COALESCE(r.cover_asset_id::text, (
		SELECT a.id::text FROM assets a
		WHERE a.resource_id=r.id AND (a.mime_type LIKE 'image/%' OR COALESCE(a.thumbnail_link,'') <> '')
		ORDER BY CASE WHEN a.mime_type LIKE 'image/%' THEN 0 ELSE 1 END, a.sort_order, a.created_at
		LIMIT 1
	)) AS cover_id,
	stats.asset_count, stats.image_count, stats.video_count
`

const publicCategoryColumns = `
	, ARRAY(SELECT c.id FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled ORDER BY c.id)
	, ARRAY(SELECT c.name FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND c.enabled AND p.enabled ORDER BY c.id)
`

const adminCategoryColumns = `
	, ARRAY(SELECT c.id FROM resource_categories rc JOIN categories c ON c.id=rc.category_id WHERE rc.resource_id=r.id ORDER BY c.id)
	, ARRAY(SELECT c.name FROM resource_categories rc JOIN categories c ON c.id=rc.category_id WHERE rc.resource_id=r.id ORDER BY c.id)
`

const resourceStatsJoin = `
	CROSS JOIN LATERAL (
		SELECT COUNT(*)::int AS asset_count,
		       (COUNT(*) FILTER (WHERE a.mime_type LIKE 'image/%'))::int AS image_count,
		       (COUNT(*) FILTER (WHERE a.mime_type LIKE 'video/%'))::int AS video_count
		FROM assets a WHERE a.resource_id=r.id
	) stats
`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanResourceCard(row rowScanner) (ResourceCard, error) {
	var item ResourceCard
	var coverID *string
	err := row.Scan(
		&item.ID, &item.Slug, &item.Title, &item.Description, &item.Category,
		&item.Featured, &item.Views, &item.CreatedAt, &coverID,
		&item.AssetCount, &item.ImageCount, &item.VideoCount, &item.CategoryIDs, &item.CategoryNames,
	)
	if err == nil { item.Category = legacyCategoryName(item.CategoryNames) }
	if err == nil && coverID != nil && *coverID != "" {
		item.CoverURL = publicThumbnailURL(item.ID, *coverID)
	}
	return item, err
}

func (a *App) publicResource(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	_, _ = a.db.Exec(r.Context(), `UPDATE resources SET views=views+1 WHERE slug=$1 AND published=true`, slug)
	row := a.db.QueryRow(r.Context(), `
		SELECT `+resourceSelectColumns+publicCategoryColumns+`
		FROM resources r `+resourceStatsJoin+` WHERE r.slug=$1 AND r.published=true
	`, slug)
	card, err := scanResourceCard(row)
	if err != nil {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	rows, err := a.db.Query(r.Context(), `
		SELECT id::text, name, mime_type, size_bytes, COALESCE(width,0), COALESCE(height,0),
		       COALESCE(duration_ms,0), COALESCE(thumbnail_link,'')
		FROM assets WHERE resource_id=$1::uuid ORDER BY sort_order, created_at, id
	`, card.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load resource files")
		return
	}
	defer rows.Close()
	assets := make([]AssetDTO, 0)
	for rows.Next() {
		var item AssetDTO
		var thumbnail string
		if err := rows.Scan(&item.ID, &item.Name, &item.MimeType, &item.SizeBytes, &item.Width, &item.Height, &item.DurationMS, &thumbnail); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read resource files")
			return
		}
		switch {
		case strings.HasPrefix(item.MimeType, "image/"):
			// The lightbox loads the full-resolution image through a signed app proxy.
			item.ContentURL = a.publicImageURL(item.ID)
		case strings.HasPrefix(item.MimeType, "video/"):
			// Video playback URLs are signed and expire after a short window.
			item.ContentURL = a.publicVideoURL(item.ID)
		}
		if thumbnail != "" || strings.HasPrefix(item.MimeType, "image/") || strings.HasPrefix(item.MimeType, "video/") {
			item.ThumbnailURL = publicThumbnailURL(card.ID, item.ID)
		}
		assets = append(assets, item)
	}
	writeJSON(w, http.StatusOK, ResourceDetail{ResourceCard: card, Assets: assets, Tags: card.CategoryNames})
}

func (a *App) adminResources(w http.ResponseWriter, r *http.Request) {
	categoryID, valid := taxonomyFilterID(r)
	if !valid { writeError(w,400,"invalid category filter"); return }
	limit, offset := pageParams(r, 30)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	status := r.URL.Query().Get("status")
	kind := r.URL.Query().Get("kind")
	if (status != "" && status != "published" && status != "unpublished" && status != "featured") || (kind != "" && kind != "image" && kind != "video") {
		writeError(w, http.StatusBadRequest, "invalid resource filter")
		return
	}
	const filters = `WHERE ($1='' OR r.title ILIKE '%'||$1||'%' OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND (c.name ILIKE '%'||$1||'%' OR p.name ILIKE '%'||$1||'%')))
		AND ($2='' OR ($2='未分类' AND NOT EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id JOIN categories p ON p.id=c.parent_id WHERE rc.resource_id=r.id AND (c.name=$2 OR p.name=$2)))
		AND ($3='' OR ($3='published' AND r.published) OR ($3='unpublished' AND NOT r.published) OR ($3='featured' AND r.featured))
		AND ($4='' OR EXISTS (SELECT 1 FROM assets a WHERE a.resource_id=r.id AND a.mime_type LIKE $4||'/%'))
		AND ($5::bigint=0 OR ($5=-1 AND NOT EXISTS (SELECT 1 FROM resource_categories rc WHERE rc.resource_id=r.id)) OR EXISTS (SELECT 1 FROM resource_categories rc JOIN categories c ON c.id=rc.category_id WHERE rc.resource_id=r.id AND (c.id=$5 OR c.parent_id=$5)))`
	rows, err := a.db.Query(r.Context(), `
		SELECT `+resourceSelectColumns+adminCategoryColumns+`, r.published
		FROM resources r `+resourceStatsJoin+`
		`+filters+`
		ORDER BY r.updated_at DESC, r.id
		LIMIT $6 OFFSET $7
	`, q, category, status, kind, categoryID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load admin resources")
		return
	}
	defer rows.Close()
	items := make([]ResourceCard, 0)
	for rows.Next() {
		var item ResourceCard
		var coverID *string
		if err := rows.Scan(
			&item.ID, &item.Slug, &item.Title, &item.Description, &item.Category,
			&item.Featured, &item.Views, &item.CreatedAt, &coverID,
			&item.AssetCount, &item.ImageCount, &item.VideoCount, &item.CategoryIDs, &item.CategoryNames, &item.Published,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read admin resources")
			return
		}
		item.Category = legacyCategoryName(item.CategoryNames)
		if coverID != nil {
			item.CoverURL = "/api/admin/assets/" + *coverID + "/content?thumbnail=1"
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil { writeError(w, http.StatusInternalServerError, "could not read admin resources"); return }
	rows.Close()
	var total int
	if err := a.db.QueryRow(r.Context(), `SELECT COUNT(*) FROM resources r `+filters, q, category, status, kind, categoryID).Scan(&total); err != nil { writeError(w, http.StatusInternalServerError, "could not count resources"); return }
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total, "limit":limit, "offset":offset})
}

// adminResourceDetail returns a saved resource snapshot regardless of publication
// status. It never increments public views or generates public media URLs.
func (a *App) adminResourceDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	var card ResourceCard
	var coverID *string
	err := a.db.QueryRow(r.Context(), `
		SELECT `+resourceSelectColumns+adminCategoryColumns+`, r.published
		FROM resources r `+resourceStatsJoin+`
		WHERE r.id=$1::uuid
	`, r.PathValue("id")).Scan(
		&card.ID, &card.Slug, &card.Title, &card.Description, &card.Category,
		&card.Featured, &card.Views, &card.CreatedAt, &coverID,
		&card.AssetCount, &card.ImageCount, &card.VideoCount, &card.CategoryIDs, &card.CategoryNames, &card.Published,
	)
	if err != nil {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	card.Category = legacyCategoryName(card.CategoryNames)
	if coverID != nil && *coverID != "" {
		card.CoverURL = "/api/admin/assets/" + *coverID + "/content?thumbnail=1"
	}
	rows, err := a.db.Query(r.Context(), `
		SELECT id::text, name, mime_type, size_bytes, COALESCE(width,0),
		       COALESCE(height,0), COALESCE(duration_ms,0)
		FROM assets WHERE resource_id=$1::uuid ORDER BY sort_order, created_at, id
	`, card.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load resource files")
		return
	}
	defer rows.Close()
	assets := make([]AssetDTO, 0)
	for rows.Next() {
		var item AssetDTO
		if err := rows.Scan(&item.ID, &item.Name, &item.MimeType, &item.SizeBytes,
			&item.Width, &item.Height, &item.DurationMS); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read resource files")
			return
		}
		if strings.HasPrefix(item.MimeType, "image/") || strings.HasPrefix(item.MimeType, "video/") {
			item.ContentURL = "/api/admin/assets/" + item.ID + "/content"
			item.ThumbnailURL = item.ContentURL + "?thumbnail=1"
		}
		assets = append(assets, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read resource files")
		return
	}
	writeJSON(w, http.StatusOK, ResourceDetail{ResourceCard: card, Assets: assets, Tags: card.CategoryNames})
}

func (a *App) adminUpdateResource(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Category    string `json:"category"`
		CategoryIDs []int64 `json:"category_ids"`
		Published   bool   `json:"published"`
		Featured    bool   `json:"featured"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.CategoryIDs==nil && input.Category!="" { writeError(w,400,"use category_ids to select existing categories"); return }
	if input.CategoryIDs!=nil && !validTaxonomyIDs(input.CategoryIDs) { writeError(w,400,"invalid category selection"); return }
	if input.Title == "" || len(input.Title) > 180 || len(input.Description) > 3000 {
		writeError(w, http.StatusBadRequest, "title, category or description is invalid")
		return
	}
	ctx:=r.Context()
	tx,err:=a.db.Begin(ctx)
	if err!=nil { writeError(w,500,"could not begin resource update"); return }
	defer tx.Rollback(ctx)
	var resourceID string
	err = tx.QueryRow(ctx, `
		UPDATE resources
		SET title=$2, description=$3, published=$4, featured=$5,
		    metadata_locked=true, updated_at=NOW()
		WHERE id=$1::uuid
		RETURNING id::text
	`, r.PathValue("id"), input.Title, input.Description, input.Published, input.Featured).Scan(&resourceID)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "resource not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update resource")
		return
	}
	if input.CategoryIDs!=nil {
		if err:=replaceResourceTaxonomy(ctx,tx,resourceID,input.CategoryIDs);err!=nil {
			if errors.Is(err,errInvalidTaxonomy) { writeError(w,400,err.Error()); return }
			writeError(w,500,"could not save categories"); return
		}
	}
	if tx.Commit(ctx)!=nil { writeError(w,500,"could not commit resource update"); return }
	result := map[string]any{"updated": true}
	if !input.Published {
		if err := a.purgeThumbnailPrefix(r, resourceID); err != nil {
			result["warning"] = "资源已取消公开，但 CDN 缓存清理失败，请重试保存或手动清理缓存。"
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) adminDriveStatus(w http.ResponseWriter, r *http.Request) {
	var connected bool
	_ = a.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM drive_credentials WHERE id=1)`).Scan(&connected)
	root, _ := a.rootFolderID(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"connected":      connected,
		"configured":     a.cfg.GoogleClientID != "",
		"root_folder_id": root,
	})
}

func (a *App) adminDriveConnect(w http.ResponseWriter, r *http.Request) {
	if a.cfg.GoogleClientID == "" {
		writeError(w, http.StatusBadRequest, "configure Google OAuth client first")
		return
	}
	redirectURL, err := publicOrigin(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "open MediaHub through its Cloudflare HTTPS domain before connecting Google Drive")
		return
	}
	redirectURL += "/api/admin/drive/callback"
	state := randomState()
	http.SetCookie(w, &http.Cookie{
		Name: "mh_oauth_state", Value: state, Path: "/api/admin/drive",
		HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		MaxAge: 600,
	})
	authURL := a.oauthConfig(redirectURL).AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent"),
	)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (a *App) adminDriveCallback(w http.ResponseWriter, r *http.Request) {
	if providerError := r.URL.Query().Get("error"); providerError != "" {
		http.Redirect(w, r, "/admin?drive=error", http.StatusFound)
		return
	}
	stateCookie, err := r.Cookie("mh_oauth_state")
	if err != nil || stateCookie.Value == "" || stateCookie.Value != r.URL.Query().Get("state") {
		writeError(w, http.StatusBadRequest, "OAuth state mismatch")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "mh_oauth_state", Value: "", Path: "/api/admin/drive", HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	redirectURL, originErr := publicOrigin(r)
	if originErr != nil {
		writeError(w, http.StatusBadRequest, "Google OAuth callback must use the same trusted HTTPS domain")
		return
	}
	redirectURL += "/api/admin/drive/callback"
	token, err := a.oauthConfig(redirectURL).Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		writeError(w, http.StatusBadGateway, "Google OAuth exchange failed")
		return
	}
	if token.RefreshToken == "" {
		if previous, err := a.loadDriveToken(r.Context()); err == nil {
			token.RefreshToken = previous.RefreshToken
		}
	}
	if token.RefreshToken == "" {
		writeError(w, http.StatusBadRequest, "Google did not return a refresh token; disconnect and reconnect with consent")
		return
	}
	if err := a.saveDriveToken(r.Context(), token); err != nil {
		writeError(w, http.StatusInternalServerError, "could not securely save Google credentials")
		return
	}
	_ = a.purgeThumbnailPrefix(r, "")
	http.Redirect(w, r, "/admin?drive=connected", http.StatusFound)
}

func (a *App) adminDriveDisconnect(w http.ResponseWriter, r *http.Request) {
	a.driveMu.Lock()
	_, err := a.db.Exec(r.Context(), `DELETE FROM drive_credentials WHERE id=1`)
	if err != nil {
		a.driveMu.Unlock()
		writeError(w, http.StatusInternalServerError, "could not disconnect Google Drive")
		return
	}
	a.resetDriveClientLocked()
	a.driveMu.Unlock()
	result := map[string]any{"connected": false}
	if err := a.purgeThumbnailPrefix(r, ""); err != nil {
		result["warning"] = "已断开授权，但 CDN 缓存清理失败，请手动清理缓存。"
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) adminSetRootFolder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		FolderID string `json:"folder_id"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	input.FolderID = strings.TrimSpace(input.FolderID)
	if len(input.FolderID) < 5 || len(input.FolderID) > 200 {
		writeError(w, http.StatusBadRequest, "Google Drive folder ID is invalid")
		return
	}
	_, err := a.db.Exec(r.Context(), `
		INSERT INTO app_settings(key,value,updated_at) VALUES('root_folder_id',$1,NOW())
		ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value, updated_at=NOW()
	`, input.FolderID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save root folder")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (a *App) adminStartSync(w http.ResponseWriter, r *http.Request) {
	purgeOrigin := ""
	if a.thumbnailCDNEnabled() {
		var err error
		purgeOrigin, err = thumbnailCacheOrigin(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "could not determine trusted Cloudflare public domain for cache invalidation")
			return
		}
	}
	a.syncMu.Lock()
	if a.syncState.Running {
		a.syncMu.Unlock()
		writeError(w, http.StatusConflict, "sync is already running")
		return
	}
	a.syncState = SyncState{Running: true, StartedAt: time.Now().UTC()}
	a.syncMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		result, err := a.syncDrive(ctx)
		// Stable thumbnail URLs must be invalidated after metadata changes, even on partial sync.
		purgeErr := a.purgeThumbnailPrefixAtOrigin(purgeOrigin, "")
		if err == nil && purgeErr != nil {
			err = fmt.Errorf("Drive sync completed, but CDN thumbnail purge failed; retry sync or purge manually")
		}
		a.syncMu.Lock()
		a.syncState.Running = false
		a.syncState.FinishedAt = time.Now().UTC()
		a.syncState.Resources = result.Resources
		a.syncState.Assets = result.Assets
		if err != nil {
			a.syncState.LastError = err.Error()
		} else {
			a.syncState.LastError = ""
		}
		a.syncMu.Unlock()
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{"started": true})
}

func (a *App) adminSyncStatus(w http.ResponseWriter, r *http.Request) {
	a.syncMu.RLock()
	state := a.syncState
	a.syncMu.RUnlock()
	writeJSON(w, http.StatusOK, state)
}

func randomState() string {
	return randomUUID() + randomUUID()
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (a *App) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}
