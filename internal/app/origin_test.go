package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func cloudflareRequest(host string) *http.Request {
	r := httptest.NewRequest("GET", "http://"+host+"/", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	r.Header.Set("CF-Connecting-IP", "203.0.113.10")
	r.Header.Set("CF-Ray", "abc123-SJC")
	return r
}

func TestPublicOriginUsesCloudflareHTTPSHost(t *testing.T) {
	r := cloudflareRequest("mp.hcsi.cc")
	got, err := publicOrigin(r)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://mp.hcsi.cc" {
		t.Fatalf("publicOrigin() = %q, want %q", got, "https://mp.hcsi.cc")
	}
}

func TestPublicOriginAcceptsOtherSubdomainsInOwnedZone(t *testing.T) {
	r := cloudflareRequest("media.hcsi.cc")
	got, err := publicOrigin(r)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://media.hcsi.cc" {
		t.Fatalf("publicOrigin() = %q, want %q", got, "https://media.hcsi.cc")
	}
}

func TestPublicOriginRejectsUntrustedProxyHeaders(t *testing.T) {
	r := httptest.NewRequest("GET", "http://mp.hcsi.cc/", nil)
	r.Header.Set("X-Forwarded-Proto", "https")
	if _, err := publicOrigin(r); err == nil {
		t.Fatal("expected an untrusted request to be rejected")
	}
}

func TestPublicOriginRejectsForeignHostEvenWithCloudflareHeaders(t *testing.T) {
	r := cloudflareRequest("attacker.example")
	if _, err := publicOrigin(r); err == nil {
		t.Fatal("expected a hostname outside hcsi.cc to be rejected")
	}
}

func TestPublicOriginRejectsInsecureCloudflareRequest(t *testing.T) {
	r := cloudflareRequest("mp.hcsi.cc")
	r.Header.Set("X-Forwarded-Proto", "http")
	if _, err := publicOrigin(r); err == nil {
		t.Fatal("expected an HTTP Cloudflare request to be rejected")
	}
}

func TestPublicOriginSupportsLocalDevelopment(t *testing.T) {
	r := httptest.NewRequest("GET", "http://localhost:8080/", nil)
	got, err := publicOrigin(r)
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://localhost:8080" {
		t.Fatalf("publicOrigin() = %q, want %q", got, "http://localhost:8080")
	}
}

func TestPublicOriginRejectsMalformedHost(t *testing.T) {
	r := cloudflareRequest("mp.hcsi.cc")
	r.Host = "mp.hcsi.cc/path"
	if _, err := publicOrigin(r); err == nil {
		t.Fatal("expected malformed host to be rejected")
	}
}

func TestThumbnailCacheOriginAlwaysTargetsCanonicalHostname(t *testing.T) {
	for _, host := range []string{"mp.hcsi.cc", "media.hcsi.cc"} {
		got, err := thumbnailCacheOrigin(cloudflareRequest(host))
		if err != nil {
			t.Fatalf("thumbnailCacheOrigin(%q): %v", host, err)
		}
		if got != "https://mp.hcsi.cc" {
			t.Fatalf("thumbnailCacheOrigin(%q) = %q, want canonical hostname", host, got)
		}
	}
}

func TestSharedThumbnailCacheIsRestrictedToCanonicalHostname(t *testing.T) {
	if !isCanonicalThumbnailHost("mp.hcsi.cc") {
		t.Fatal("canonical hostname should be cacheable")
	}
	if isCanonicalThumbnailHost("media.hcsi.cc") {
		t.Fatal("alias hostname must not use shared CDN caching")
	}
}
