package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const publicThumbnailPrefix = "/api/public/thumbnails/"
const canonicalThumbnailHostname = "mp.hcsi.cc"

// thumbnailCacheOrigin validates the incoming Cloudflare request but always
// targets the one hostname configured for shared caching. This keeps cache
// invalidation correct even when admins access the app through an alias.
func thumbnailCacheOrigin(r *http.Request) (string, error) {
	if _, err := publicOrigin(r); err != nil {
		return "", err
	}
	return "https://" + canonicalThumbnailHostname, nil
}

func isCanonicalThumbnailHost(host string) bool {
	return strings.EqualFold(host, canonicalThumbnailHostname)
}

var canonicalThumbnailUUID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func canonicalThumbnailPath(r *http.Request) bool {
	resourceID, assetID := r.PathValue("resource"), r.PathValue("id")
	return canonicalThumbnailUUID.MatchString(resourceID) && canonicalThumbnailUUID.MatchString(assetID) &&
		r.URL.EscapedPath() == publicThumbnailURL(resourceID, assetID) && r.URL.RawQuery == "" && !r.URL.ForceQuery
}

func publicThumbnailURL(resourceID, assetID string) string {
	return publicThumbnailPrefix + url.PathEscape(resourceID) + "/" + url.PathEscape(assetID)
}

func thumbnailCacheControl(admin, edge bool) string {
	if admin {
		return "private, no-store"
	}
	if edge {
		// Browsers revalidate on reuse; Cloudflare can cache for five minutes.
		// Keep the shared TTL short as a fallback when a purge fails.
		return "public, max-age=0, s-maxage=300, must-revalidate"
	}
	return "private, no-cache"
}

func (a *App) thumbnailCDNEnabled() bool {
	return a.cfg.CloudflareZoneID != "" && a.cfg.CloudflareCachePurgeToken != ""
}

// Unlike the original-media proxy, this endpoint can only return validated,
// bounded thumbnail bytes. All errors and noncanonical requests are no-store.
func (a *App) publicThumbnail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !canonicalThumbnailPath(r) {
		http.NotFound(w, r)
		return
	}
	if !a.allowPublicMedia(r) {
		w.Header().Set("Retry-After", "60")
		http.Error(w, "too many media requests", http.StatusTooManyRequests)
		return
	}
	var driveID, version, hint string
	err := a.db.QueryRow(r.Context(), `SELECT a.drive_file_id, COALESCE(a.modified_time::text,''), COALESCE(a.thumbnail_link,'')
		FROM assets a JOIN resources res ON res.id=a.resource_id
		WHERE a.id=$1::uuid AND res.id=$2::uuid AND res.published=true`,
		r.PathValue("id"), r.PathValue("resource")).Scan(&driveID, &version, &hint)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	client, err := a.driveClient(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "media storage is not connected")
		return
	}
	edge := false
	if a.thumbnailCDNEnabled() {
		_, originErr := thumbnailCacheOrigin(r)
		edge = originErr == nil && isCanonicalThumbnailHost(r.Host)
	}
	if !a.serveThumbnail(w, r, client, driveID, version, hint, false, edge) {
		http.NotFound(w, r)
	}
}

// Purge only the affected resource prefix, or all thumbnail paths on Drive
// sync / disconnect. Never purge other websites or the entire zone.
func (a *App) purgeThumbnailPrefix(r *http.Request, resourceID string) error {
	if !a.thumbnailCDNEnabled() {
		return nil
	}
	origin, err := thumbnailCacheOrigin(r)
	if err != nil {
		return fmt.Errorf("could not determine trusted Cloudflare request for cache purge: %w", err)
	}
	return a.purgeThumbnailPrefixAtOrigin(origin, resourceID)
}

func (a *App) purgeThumbnailPrefixAtOrigin(origin, resourceID string) (err error) {
	if !a.thumbnailCDNEnabled() {
		return nil
	}
	defer func() {
		if err != nil {
			log.Printf("Cloudflare thumbnail purge failed: %v", err)
		}
	}()
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !isCanonicalThumbnailHost(u.Hostname()) || u.Port() != "" {
		return fmt.Errorf("invalid public origin")
	}
	prefix := u.Host + publicThumbnailPrefix
	if resourceID != "" {
		prefix += url.PathEscape(resourceID) + "/"
	}
	body, err := json.Marshal(map[string][]string{"prefixes": {prefix}})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.cloudflare.com/client/v4/zones/"+a.cfg.CloudflareZoneID+"/purge_cache", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("could not prepare purge request")
	}
	req.Header.Set("Authorization", "Bearer "+a.cfg.CloudflareCachePurgeToken)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("purge request failed: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Success bool `json:"success"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result) != nil || !result.Success {
		return fmt.Errorf("purge was not accepted (HTTP %d)", resp.StatusCode)
	}
	return nil
}
