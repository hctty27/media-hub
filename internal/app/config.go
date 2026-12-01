package app

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	AdminPassword      string
	EncryptionKey      []byte
	CookieSecure       bool
	SessionDays        int
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	GoogleRootFolderID string
	PublicBaseURL      string
	CloudflareZoneID string
	CloudflareCachePurgeToken string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		HTTPAddr:           env("HTTP_ADDR", ":8080"),
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AdminPassword:      os.Getenv("ADMIN_PASSWORD"),
		CookieSecure:       envBool("COOKIE_SECURE", true),
		SessionDays:        envInt("SESSION_DAYS", 30),
		GoogleClientID:     strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GoogleClientSecret: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		GoogleRedirectURL:  strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URL")),
		GoogleRootFolderID: strings.TrimSpace(os.Getenv("GOOGLE_ROOT_FOLDER_ID")),
		PublicBaseURL:      strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		CloudflareZoneID: strings.TrimSpace(os.Getenv("CLOUDFLARE_ZONE_ID")),
		CloudflareCachePurgeToken: strings.TrimSpace(os.Getenv("CLOUDFLARE_CACHE_PURGE_TOKEN")),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if len(cfg.AdminPassword) < 12 {
		return Config{}, fmt.Errorf("ADMIN_PASSWORD must contain at least 12 characters")
	}
	if cfg.SessionDays < 1 || cfg.SessionDays > 90 {
		return Config{}, fmt.Errorf("SESSION_DAYS must be between 1 and 90")
	}
	keyText := strings.TrimSpace(os.Getenv("APP_ENCRYPTION_KEY"))
	if keyText == "" {
		return Config{}, fmt.Errorf("APP_ENCRYPTION_KEY is required; generate one with: openssl rand -hex 32")
	}
	key, err := hex.DecodeString(keyText)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(keyText)
		if err != nil {
			key, err = base64.StdEncoding.DecodeString(keyText)
		}
	}
	if err != nil || len(key) != 32 {
		return Config{}, fmt.Errorf("APP_ENCRYPTION_KEY must be 32 bytes encoded as 64 hex characters or base64")
	}
	cfg.EncryptionKey = key
	if (cfg.GoogleClientID == "") != (cfg.GoogleClientSecret == "") {
		return Config{}, fmt.Errorf("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must be configured together")
	}
	if cfg.GoogleClientID != "" && cfg.GoogleRedirectURL == "" {
		return Config{}, fmt.Errorf("GOOGLE_REDIRECT_URL is required when Google OAuth is configured")
	}
	if (cfg.CloudflareZoneID == "") != (cfg.CloudflareCachePurgeToken == "") {
		return Config{}, fmt.Errorf("CLOUDFLARE_ZONE_ID and CLOUDFLARE_CACHE_PURGE_TOKEN must be configured together")
	}
	if cfg.CloudflareZoneID != "" {
		if decoded, err := hex.DecodeString(cfg.CloudflareZoneID); err != nil || len(decoded) != 16 {
			return Config{}, fmt.Errorf("CLOUDFLARE_ZONE_ID must be a 32-character hexadecimal zone ID")
		}
		u, err := url.Parse(cfg.PublicBaseURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Port() != "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return Config{}, fmt.Errorf("Cloudflare thumbnail caching requires PUBLIC_BASE_URL to be an HTTPS origin without path or query")
		}
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}
