package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPublicVideoURLRequiresValidSignature(t *testing.T) {
	app := &App{cfg: Config{EncryptionKey: bytes.Repeat([]byte{0x42}, 32)}}
	mediaURL := app.publicVideoURL("asset-123")
	req := httptest.NewRequest("GET", mediaURL, nil)
	req.SetPathValue("id", "asset-123")
	if !app.validPublicVideoToken(req, "asset-123") {
		t.Fatal("generated video URL was rejected")
	}
	if app.validPublicVideoToken(req, "another-asset") {
		t.Fatal("video token was accepted for another asset")
	}

	parsed, err := url.Parse(mediaURL)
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
		"&sig=" + app.publicVideoSignature("asset-123", expired)
	expiredRequest := httptest.NewRequest("GET", expiredURL, nil)
	if app.validPublicVideoToken(expiredRequest, "asset-123") {
		t.Fatal("expired token was accepted")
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

func TestWatermarkThumbnailAddsVisibleMark(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			source.SetRGBA(x, y, color.RGBA{R: 30, G: 30, B: 30, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	watermarked, contentType, err := watermarkThumbnail(encoded.Bytes(), "12345678-1234-1234-1234-123456789012")
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "image/jpeg" {
		t.Fatalf("unexpected content type: %s", contentType)
	}
	result, _, err := image.Decode(bytes.NewReader(watermarked))
	if err != nil {
		t.Fatal(err)
	}
	maxBrightness := uint8(0)
	for y := 60; y < 80; y++ {
		for x := 16; x < 120; x++ {
			pixel := color.RGBAModel.Convert(result.At(x, y)).(color.RGBA)
			if pixel.R > maxBrightness {
				maxBrightness = pixel.R
			}
		}
	}
	if maxBrightness < 80 {
		t.Fatalf("expected a visible watermark in the preview, maximum brightness was %d", maxBrightness)
	}
}
