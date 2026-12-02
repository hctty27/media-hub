package app

import (
	"bytes"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPublicMediaURLsRequireTypeBoundSignatures(t *testing.T) {
	app := &App{cfg: Config{EncryptionKey: bytes.Repeat([]byte{0x42}, 32)}}
	videoURL := app.publicVideoURL("asset-123")
	imageURL := app.publicImageURL("asset-123")

	videoRequest := httptest.NewRequest("GET", videoURL, nil)
	if !app.validPublicVideoToken(videoRequest, "asset-123") {
		t.Fatal("generated video URL was rejected")
	}
	if app.validPublicImageToken(videoRequest, "asset-123") {
		t.Fatal("video token was accepted for an image")
	}
	imageRequest := httptest.NewRequest("GET", imageURL, nil)
	if !app.validPublicImageToken(imageRequest, "asset-123") {
		t.Fatal("generated image URL was rejected")
	}
	if app.validPublicVideoToken(imageRequest, "asset-123") {
		t.Fatal("image token was accepted for a video")
	}
	if app.validPublicImageToken(imageRequest, "another-asset") {
		t.Fatal("image token was accepted for another asset")
	}

	parsed, err := url.Parse(videoURL)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("sig", strings.Repeat("0", 64))
	parsed.RawQuery = query.Encode()
	tampered := httptest.NewRequest("GET", parsed.String(), nil)
	if app.validPublicVideoToken(tampered, "asset-123") {
		t.Fatal("tampered signature was accepted")
	}

	expired := time.Now().Add(-time.Minute).Unix()
	expiredURL := "/api/public/assets/asset-123/content?expires=" +
		strconv.FormatInt(expired, 10) +
		"&sig=" + app.publicImageSignature("asset-123", expired)
	expiredRequest := httptest.NewRequest("GET", expiredURL, nil)
	if app.validPublicImageToken(expiredRequest, "asset-123") {
		t.Fatal("expired image token was accepted")
	}

	query = parsed.Query()
	query.Set("expires", "9999999999")
	query.Set("sig", app.publicVideoSignature("asset-123", 9999999999))
	query.Set("extra", "1")
	parsed.RawQuery = query.Encode()
	extraRequest := httptest.NewRequest("GET", parsed.String(), nil)
	if app.validPublicVideoToken(extraRequest, "asset-123") {
		t.Fatal("token with unexpected query parameters was accepted")
	}
}

func TestPublicMediaRateLimit(t *testing.T) {
	app := &App{}
	request := httptest.NewRequest("GET", "/api/public/assets/asset/content", nil)
	request.RemoteAddr = "192.0.2.10:12345"
	for i := 0; i < publicMediaRateLimit; i++ {
		if !app.allowPublicMedia(request) {
			t.Fatalf("request %d was unexpectedly rejected", i+1)
		}
	}
	if app.allowPublicMedia(request) {
		t.Fatal("request above the per-minute limit was accepted")
	}
}

func TestClientIPUsesCloudflareVisitorAddress(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("CF-Connecting-IP", "203.0.113.7")
	if got := clientIP(request); got != "203.0.113.7" {
		t.Fatalf("clientIP() = %q, want Cloudflare visitor IP", got)
	}
}
