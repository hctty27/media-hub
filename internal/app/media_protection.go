package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	publicVideoTokenTTL = 4 * time.Hour
	publicImageTokenTTL = 4 * time.Hour
	publicMediaRateWindow = time.Minute
	publicMediaRateLimit = 300
)

type mediaRateLimitWindow struct {
	startedAt time.Time
	requests  int
}

// publicVideoURL creates a short-lived capability URL for a published video.
func (a *App) publicVideoURL(assetID string) string {
	expires := time.Now().Add(publicVideoTokenTTL).Unix()
	signature := a.publicVideoSignature(assetID, expires)
	return fmt.Sprintf(
		"/api/public/assets/%s/content?expires=%d&sig=%s",
		url.PathEscape(assetID), expires, signature,
	)
}

// publicImageURL authorizes a full-resolution image preview through the app proxy.
func (a *App) publicImageURL(assetID string) string {
	expires := time.Now().Add(publicImageTokenTTL).Unix()
	signature := a.publicImageSignature(assetID, expires)
	return fmt.Sprintf(
		"/api/public/assets/%s/content?expires=%d&sig=%s",
		url.PathEscape(assetID), expires, signature,
	)
}

func (a *App) publicVideoSignature(assetID string, expires int64) string {
	return a.publicMediaSignature(assetID, expires, "video")
}

func (a *App) publicImageSignature(assetID string, expires int64) string {
	return a.publicMediaSignature(assetID, expires, "image")
}

func (a *App) publicMediaSignature(assetID string, expires int64, kind string) string {
	// Derive a purpose-specific signing key instead of reusing the AES key
	// directly for message authentication.
	purpose := "media-hub:public-" + kind + "-signing-key:v1"
	deriver := hmac.New(sha256.New, a.cfg.EncryptionKey)
	_, _ = deriver.Write([]byte(purpose))
	mac := hmac.New(sha256.New, deriver.Sum(nil))
	_, _ = fmt.Fprintf(mac, "media-hub:public-%s:v1\n%s\n%d", kind, assetID, expires)
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *App) validPublicVideoToken(r *http.Request, assetID string) bool {
	return a.validPublicMediaToken(r, assetID, "video")
}

func (a *App) validPublicImageToken(r *http.Request, assetID string) bool {
	return a.validPublicMediaToken(r, assetID, "image")
}

// validPublicMediaToken accepts only the exact signed query generated for the
// requested media kind. Extra parameters, expired tokens and cross-kind token
// reuse are rejected.
func (a *App) validPublicMediaToken(r *http.Request, assetID, kind string) bool {
	var ttl time.Duration
	var signature string
	switch kind {
	case "image":
		ttl = publicImageTokenTTL
	case "video":
		ttl = publicVideoTokenTTL
	default:
		return false
	}

	query := r.URL.Query()
	if len(query) != 2 || len(query["expires"]) != 1 || len(query["sig"]) != 1 {
		return false
	}
	expires, err := strconv.ParseInt(query.Get("expires"), 10, 64)
	if err != nil {
		return false
	}
	now := time.Now().Unix()
	if expires <= now || expires > now+int64(ttl/time.Second)+60 {
		return false
	}
	supplied, err := hex.DecodeString(query.Get("sig"))
	if err != nil {
		return false
	}
	switch kind {
	case "image":
		signature = a.publicImageSignature(assetID, expires)
	case "video":
		signature = a.publicVideoSignature(assetID, expires)
	}
	expected, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	return hmac.Equal(supplied, expected)
}

// allowPublicMedia applies a per-client fixed-window guard to public media requests.
// Behind Cloudflare, CF-Connecting-IP identifies the visitor.
func (a *App) allowPublicMedia(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now()

	a.mediaRateMu.Lock()
	defer a.mediaRateMu.Unlock()
	if a.mediaRate == nil {
		a.mediaRate = make(map[string]mediaRateLimitWindow)
	}
	window, ok := a.mediaRate[ip]
	if !ok && len(a.mediaRate) >= 8192 {
		for key, entry := range a.mediaRate {
			if now.Sub(entry.startedAt) >= publicMediaRateWindow || now.Before(entry.startedAt) {
				delete(a.mediaRate, key)
			}
		}
		if len(a.mediaRate) >= 8192 {
			return false
		}
	}
	if !ok || now.Sub(window.startedAt) >= publicMediaRateWindow || now.Before(window.startedAt) {
		window = mediaRateLimitWindow{startedAt: now}
	}
	if window.requests >= publicMediaRateLimit {
		a.mediaRate[ip] = window
		return false
	}
	window.requests++
	a.mediaRate[ip] = window

	if len(a.mediaRate) > 8192 {
		for key, entry := range a.mediaRate {
			if now.Sub(entry.startedAt) >= publicMediaRateWindow || now.Before(entry.startedAt) {
				delete(a.mediaRate, key)
			}
		}
	}
	return true
}
