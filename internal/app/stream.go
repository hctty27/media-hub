package app

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) publicAssetContent(w http.ResponseWriter, r *http.Request) {
	a.streamAsset(w, r, false)
}

func (a *App) adminAssetContent(w http.ResponseWriter, r *http.Request) {
	a.streamAsset(w, r, true)
}

func (a *App) streamAsset(w http.ResponseWriter, r *http.Request, admin bool) {
	assetID := r.PathValue("id")
	var driveFileID, mimeType, thumbnailLink, name, version string
	query := `
		SELECT a.drive_file_id, a.mime_type, COALESCE(a.thumbnail_link,''), a.name, COALESCE(a.modified_time::text,'')
		FROM assets a JOIN resources res ON res.id=a.resource_id
		WHERE a.id=$1::uuid
	`
	if !admin {
		query += ` AND res.published=true`
	}
	err := a.db.QueryRow(r.Context(), query, assetID).Scan(&driveFileID, &mimeType, &thumbnailLink, &name, &version)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	client, err := a.driveClient(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "media storage is not connected")
		return
	}

	if r.URL.Query().Get("thumbnail") == "1" {
		a.serveThumbnail(w, r, client, driveFileID, version, thumbnailLink, admin)
		return
	}
	target := driveAPIBase + "/files/" + url.PathEscape(driveFileID) + "?alt=media&supportsAllDrives=true"
	isThumbnail := false
	a.perf.active.Add(1)
	defer a.perf.active.Add(-1)
	a.perf.mediaRequests.Add(1)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target, nil)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not prepare media request")
		return
	}
	if !isThumbnail && r.Header.Get("Range") != "" {
		req.Header.Set("Range", r.Header.Get("Range"))
	}
	started := time.Now()
	resp, err := client.Do(req)
	a.perf.upstreamMillis.Add(uint64(time.Since(started).Milliseconds()))
	a.perf.upstreamRequests.Add(1)
	if err != nil {
		a.perf.errors.Add(1)
		writeError(w, http.StatusBadGateway, "Google Drive media request failed")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 { a.perf.rateLimits.Add(1) }
	if resp.StatusCode >= 400 { a.perf.errors.Add(1) }
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
		if value := resp.Header.Get("Content-Range"); value != "" {
			w.Header().Set("Content-Range", value)
		}
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
		writeError(w, http.StatusNotFound, "media is unavailable")
		return
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Google Drive returned %s", resp.Status))
		return
	}

	for _, header := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag"} {
		if value := resp.Header.Get(header); value != "" {
			w.Header().Set(header, value)
		}
	}
	if w.Header().Get("Content-Type") == "" {
		contentType := mimeType
		if isThumbnail {
			contentType = "image/jpeg"
		}
		if contentType == "" {
			contentType = mime.TypeByExtension(filepath.Ext(name))
		}
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		w.Header().Set("Content-Type", contentType)
	}
	if admin {
		w.Header().Set("Cache-Control", "private, no-store")
	} else {
		w.Header().Set("Cache-Control", "private, no-cache")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if resp.StatusCode == http.StatusPartialContent {
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if r.Method == http.MethodHead { return }
	n, err := io.Copy(w, resp.Body)
	a.perf.bytes.Add(uint64(n))
	if err != nil && r.Context().Err() == nil { a.perf.errors.Add(1) }
}
