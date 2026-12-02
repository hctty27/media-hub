package app

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	driveReadonlyScope = "https://www.googleapis.com/auth/drive.readonly"
	driveFolderMIME    = "application/vnd.google-apps.folder"
	driveAPIBase       = "https://www.googleapis.com/drive/v3"
)

type driveFile struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	MimeType      string `json:"mimeType"`
	Size          string `json:"size"`
	ModifiedTime  string `json:"modifiedTime"`
	ThumbnailLink string `json:"thumbnailLink"`
	Description   string `json:"description"`
	Capabilities  struct {
		CanDownload *bool `json:"canDownload"`
	} `json:"capabilities"`
	ImageMediaMetadata struct {
		Width  int64 `json:"width"`
		Height int64 `json:"height"`
	} `json:"imageMediaMetadata"`
	VideoMediaMetadata struct {
		Width          int64  `json:"width"`
		Height         int64  `json:"height"`
		DurationMillis string `json:"durationMillis"`
	} `json:"videoMediaMetadata"`
}

type driveListResponse struct {
	Files         []driveFile `json:"files"`
	NextPageToken string      `json:"nextPageToken"`
}

type syncResult struct {
	Resources int `json:"resources"`
	Assets    int `json:"assets"`
}

func (a *App) oauthConfig(redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     a.cfg.GoogleClientID,
		ClientSecret: a.cfg.GoogleClientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{driveReadonlyScope},
		Endpoint:     google.Endpoint,
	}
}

func (a *App) encrypt(plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(a.cfg.EncryptionKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plain, nil)...), nil
}

func (a *App) decrypt(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(a.cfg.EncryptionKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, fmt.Errorf("encrypted token is invalid")
	}
	nonce := ciphertext[:gcm.NonceSize()]
	return gcm.Open(nil, nonce, ciphertext[gcm.NonceSize():], nil)
}

func (a *App) storeDriveToken(ctx context.Context, token *oauth2.Token) error {
	raw, err := json.Marshal(token)
	if err != nil {
		return err
	}
	encrypted, err := a.encrypt(raw)
	if err != nil {
		return err
	}
	_, err = a.db.Exec(ctx, `
		INSERT INTO drive_credentials(id, encrypted_token, updated_at) VALUES(1, $1, NOW())
		ON CONFLICT(id) DO UPDATE SET encrypted_token=EXCLUDED.encrypted_token, updated_at=NOW()
	`, encrypted)
	return err
}

func (a *App) loadDriveToken(ctx context.Context) (*oauth2.Token, error) {
	var encrypted []byte
	if err := a.db.QueryRow(ctx, `SELECT encrypted_token FROM drive_credentials WHERE id=1`).Scan(&encrypted); err != nil {
		return nil, err
	}
	raw, err := a.decrypt(encrypted)
	if err != nil {
		return nil, err
	}
	var token oauth2.Token
	if err := json.Unmarshal(raw, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

func (a *App) driveClient(ctx context.Context) (*http.Client, error) {
	a.driveMu.Lock()
	defer a.driveMu.Unlock()
	if a.cfg.GoogleClientID == "" {
		return nil, fmt.Errorf("Google OAuth is not configured")
	}
	if a.driveHTTP != nil {
		return a.driveHTTP, nil
	}
	token, err := a.loadDriveToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("Google Drive is not connected")
	}
	// Token refresh must not inherit the lifetime of the first media request.
	refreshContext := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: 20 * time.Second})
	source := &persistingTokenSource{
		app: a, source: a.oauthConfig("").TokenSource(refreshContext, token),
		last: *token, generation: a.driveGeneration,
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 64
	transport.MaxIdleConnsPerHost = 16
	transport.ResponseHeaderTimeout = 30 * time.Second
	client := &http.Client{Transport: &oauth2.Transport{Source: source, Base: transport}}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		host := strings.ToLower(req.URL.Hostname())
		port := req.URL.Port()
		if req.URL.Scheme != "https" || req.URL.User != nil || (port != "" && port != "443") {
			return http.ErrUseLastResponse
		}
		allowed := host == "googleapis.com" || strings.HasSuffix(host, ".googleapis.com") ||
			host == "googleusercontent.com" || strings.HasSuffix(host, ".googleusercontent.com") ||
			host == "usercontent.google.com" || strings.HasSuffix(host, ".usercontent.google.com") ||
			host == "drive.google.com"
		if !allowed {
			return http.ErrUseLastResponse
		}
		if len(via) >= 10 {
			return fmt.Errorf("too many Google Drive redirects")
		}
		return nil
	}
	a.driveHTTP = client
	return client, nil
}

func (a *App) saveDriveToken(ctx context.Context, token *oauth2.Token) error {
	a.driveMu.Lock()
	defer a.driveMu.Unlock()
	if err := a.storeDriveToken(ctx, token); err != nil {
		return err
	}
	a.resetDriveClientLocked()
	return nil
}

// Caller holds driveMu. In-flight requests may finish, but stale token sources
// cannot persist credentials or seed cache entries for a new connection.
func (a *App) resetDriveClientLocked() {
	a.driveGeneration++
	if a.driveHTTP != nil {
		if t, ok := a.driveHTTP.Transport.(*oauth2.Transport); ok {
			if base, ok := t.Base.(*http.Transport); ok { base.CloseIdleConnections() }
		}
	}
	a.driveHTTP = nil
	a.thumbs.clear()
}

func (a *App) rootFolderID(ctx context.Context) (string, error) {
	var value string
	err := a.db.QueryRow(ctx, `SELECT value FROM app_settings WHERE key='root_folder_id'`).Scan(&value)
	if err == nil && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value), nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return a.cfg.GoogleRootFolderID, nil
}

func (a *App) listDriveChildren(ctx context.Context, client *http.Client, parentID string) ([]driveFile, error) {
	var all []driveFile
	pageToken := ""
	for {
		values := url.Values{}
		values.Set("q", "'"+parentID+"' in parents and trashed = false")
		values.Set("pageSize", "1000")
		values.Set("orderBy", "name")
		values.Set("fields", "nextPageToken,files(id,name,mimeType,size,modifiedTime,thumbnailLink,description,imageMediaMetadata(width,height),videoMediaMetadata(width,height,durationMillis),capabilities(canDownload))")
		values.Set("supportsAllDrives", "true")
		values.Set("includeItemsFromAllDrives", "true")
		if pageToken != "" {
			values.Set("pageToken", pageToken)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, driveAPIBase+"/files?"+values.Encode(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			return nil, fmt.Errorf("Google Drive list returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
		}
		var result driveListResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		all = append(all, result.Files...)
		pageToken = result.NextPageToken
		if pageToken == "" {
			break
		}
	}
	return all, nil
}

func (a *App) syncDrive(ctx context.Context) (syncResult, error) {
	var result syncResult
	client, err := a.driveClient(ctx)
	if err != nil {
		return result, err
	}
	root, err := a.rootFolderID(ctx)
	if err != nil {
		return result, err
	}
	if root == "" {
		return result, fmt.Errorf("set a Google Drive root folder ID before syncing")
	}
	children, err := a.listDriveChildren(ctx, client, root)
	if err != nil {
		return result, err
	}
	visited := make(map[string]bool)
	for _, item := range children {
		if item.MimeType == driveFolderMIME {
			resourceID, err := a.upsertResource(ctx, "folder:"+item.ID, item.Name, item.Description)
			if err != nil {
				return result, err
			}
			result.Resources++
			media, err := a.collectFolderMedia(ctx, client, item.ID, visited, 0)
			if err != nil {
				return result, err
			}
			for index, file := range media {
				if err := a.upsertAsset(ctx, resourceID, file, index); err != nil {
					return result, err
				}
				result.Assets++
			}
			continue
		}
		if isMediaFile(item) {
			resourceID, err := a.upsertResource(ctx, "file:"+item.ID, titleWithoutExtension(item.Name), item.Description)
			if err != nil {
				return result, err
			}
			result.Resources++
			if err := a.upsertAsset(ctx, resourceID, item, 0); err != nil {
				return result, err
			}
			result.Assets++
		}
	}
	return result, nil
}

func (a *App) collectFolderMedia(ctx context.Context, client *http.Client, folderID string, visited map[string]bool, depth int) ([]driveFile, error) {
	if depth > 12 || visited[folderID] {
		return nil, nil
	}
	visited[folderID] = true
	children, err := a.listDriveChildren(ctx, client, folderID)
	if err != nil {
		return nil, err
	}
	var result []driveFile
	for _, child := range children {
		if child.MimeType == driveFolderMIME {
			nested, err := a.collectFolderMedia(ctx, client, child.ID, visited, depth+1)
			if err != nil {
				return nil, err
			}
			result = append(result, nested...)
		} else if isMediaFile(child) {
			result = append(result, child)
		}
	}
	return result, nil
}

func isMediaFile(file driveFile) bool {
	if file.Capabilities.CanDownload != nil && !*file.Capabilities.CanDownload {
		return false
	}
	if strings.HasPrefix(file.MimeType, "image/") || strings.HasPrefix(file.MimeType, "video/") {
		return true
	}
	ext := strings.ToLower(filepath.Ext(file.Name))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".avif", ".bmp", ".heic",
		".mp4", ".m4v", ".mov", ".webm", ".mkv", ".avi", ".mpeg", ".mpg":
		return true
	default:
		return false
	}
}

func (a *App) upsertResource(ctx context.Context, sourceID, title, description string) (string, error) {
	id := randomUUID()
	slug := makeSlug(title) + "-" + shortHash(sourceID)
	var result string
	err := a.db.QueryRow(ctx, `
		INSERT INTO resources(id, source_id, slug, title, description, category)
		VALUES($1, $2, $3, $4, $5, '未分类')
		ON CONFLICT(source_id) DO UPDATE SET updated_at=NOW()
		RETURNING id::text
	`, id, sourceID, slug, title, description).Scan(&result)
	return result, err
}

func (a *App) upsertAsset(ctx context.Context, resourceID string, file driveFile, order int) error {
	size, _ := strconv.ParseInt(file.Size, 10, 64)
	width, height := file.ImageMediaMetadata.Width, file.ImageMediaMetadata.Height
	duration, _ := strconv.ParseInt(file.VideoMediaMetadata.DurationMillis, 10, 64)
	if width == 0 {
		width = file.VideoMediaMetadata.Width
	}
	if height == 0 {
		height = file.VideoMediaMetadata.Height
	}
	modified := time.Now().UTC()
	if file.ModifiedTime != "" {
		if parsed, err := time.Parse(time.RFC3339, file.ModifiedTime); err == nil {
			modified = parsed
		}
	}
	mimeType := file.MimeType
	thumbnailLink := safeThumbnailURL(file.ThumbnailLink)
	if mimeType == "" {
		mimeType = mime.TypeByExtension(filepath.Ext(file.Name))
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	_, err := a.db.Exec(ctx, `
		INSERT INTO assets(id, resource_id, drive_file_id, name, mime_type, size_bytes, modified_time, thumbnail_link, width, height, duration_ms, sort_order)
		VALUES($1, $2, $3, $4, $5, $6, $7, NULLIF($8,''), $9, $10, $11, $12)
		ON CONFLICT(drive_file_id) DO UPDATE SET
			resource_id=EXCLUDED.resource_id,
			name=EXCLUDED.name,
			mime_type=EXCLUDED.mime_type,
			size_bytes=EXCLUDED.size_bytes,
			modified_time=EXCLUDED.modified_time,
			thumbnail_link=EXCLUDED.thumbnail_link,
			width=EXCLUDED.width,
			height=EXCLUDED.height,
			duration_ms=EXCLUDED.duration_ms,
			sort_order=EXCLUDED.sort_order,
			updated_at=NOW()
	`, randomUUID(), resourceID, file.ID, file.Name, mimeType, size, modified, thumbnailLink, width, height, duration, order)
	return err
}

func safeThumbnailURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || (parsed.Port() != "" && parsed.Port() != "443") {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "googleusercontent.com" || strings.HasSuffix(host, ".googleusercontent.com") || host == "googleapis.com" || strings.HasSuffix(host, ".googleapis.com") {
		return raw
	}
	return ""
}

func makeSlug(value string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "resource"
	}
	if len([]rune(s)) > 48 {
		s = string([]rune(s)[:48])
	}
	return s
}

func titleWithoutExtension(name string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name
	}
	return strings.TrimSuffix(name, ext)
}

func randomUUID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	hexValue := hex.EncodeToString(raw[:])
	return hexValue[:8] + "-" + hexValue[8:12] + "-" + hexValue[12:16] + "-" + hexValue[16:20] + "-" + hexValue[20:]
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:4])
}
