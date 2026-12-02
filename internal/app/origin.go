package app

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const publicDomainRoot = "hcsi.cc"

// publicOrigin derives the external origin from the Host header only when the
// request is demonstrably coming through Cloudflare over HTTPS. The origin is
// never taken from X-Forwarded-Host or another client-controlled URL header.
func publicOrigin(r *http.Request) (string, error) {
	if r == nil {
		return "", fmt.Errorf("request is required")
	}
	rawHost := strings.TrimSpace(r.Host)
	if rawHost == "" || strings.ContainsAny(rawHost, "\r\n\t /\\?#@") {
		return "", fmt.Errorf("invalid request host")
	}

	u, err := url.Parse("https://" + rawHost)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("invalid request host")
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || strings.HasSuffix(host, ".") || !validOriginHostname(host) {
		return "", fmt.Errorf("invalid request hostname")
	}

	if isLocalOriginHost(host) {
		scheme := "http"
		forwardedProto := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")))
		if r.TLS != nil || forwardedProto == "https" {
			scheme = "https"
		} else if forwardedProto != "" && forwardedProto != "http" {
			return "", fmt.Errorf("invalid forwarded protocol")
		}
		return scheme + "://" + strings.ToLower(u.Host), nil
	}

	if !isHCsiHost(host) {
		return "", fmt.Errorf("request hostname is outside the configured public domain")
	}
	if u.Port() != "" {
		return "", fmt.Errorf("public request host must not include a port")
	}
	if !isCloudflareOriginRequest(r) {
		return "", fmt.Errorf("public origin must be derived from a Cloudflare edge request")
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return "", fmt.Errorf("public origin requires HTTPS")
	}
	return "https://" + host, nil
}

func isCloudflareOriginRequest(r *http.Request) bool {
	return net.ParseIP(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))) != nil &&
		strings.TrimSpace(r.Header.Get("CF-Ray")) != ""
}

func isLocalOriginHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isHCsiHost(host string) bool {
	return host == publicDomainRoot || strings.HasSuffix(host, "."+publicDomainRoot)
}

func validOriginHostname(host string) bool {
	if len(host) > 253 {
		return false
	}
	if isLocalOriginHost(host) {
		return true
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
				return false
			}
		}
	}
	return true
}
