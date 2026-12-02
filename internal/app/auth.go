package app

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const sessionCookieName = "mh_session"

func (a *App) adminLogin(w http.ResponseWriter, r *http.Request) {
	if !a.allowLogin(r) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts; try again later")
		return
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if subtle.ConstantTimeCompare([]byte(input.Password), []byte(a.cfg.AdminPassword)) != 1 {
		a.recordLoginFailure(r)
		writeError(w, http.StatusUnauthorized, "incorrect password")
		return
	}
	a.clearLoginAttempts(r)

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	expires := time.Now().Add(time.Duration(a.cfg.SessionDays) * 24 * time.Hour)
	ctx := r.Context()
	if _, err := a.db.Exec(ctx, `DELETE FROM admin_sessions WHERE expires_at < NOW()`); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	if _, err := a.db.Exec(ctx, `INSERT INTO admin_sessions(token_hash, expires_at) VALUES($1, $2)`, hash[:], expires); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", HttpOnly: true,
		Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
		Expires: expires, MaxAge: int(time.Until(expires).Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true})
}

func (a *App) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			writeError(w, http.StatusUnauthorized, "admin login required")
			return
		}
		hash := sha256.Sum256([]byte(cookie.Value))
		var valid bool
		err = a.db.QueryRow(r.Context(),
			`SELECT EXISTS(SELECT 1 FROM admin_sessions WHERE token_hash=$1 AND expires_at > NOW())`,
			hash[:]).Scan(&valid)
		if err != nil || !valid {
			http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true, Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
			writeError(w, http.StatusUnauthorized, "admin session expired")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) adminMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": true})
}

func (a *App) adminLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		hash := sha256.Sum256([]byte(cookie.Value))
		_, _ = a.db.Exec(r.Context(), `DELETE FROM admin_sessions WHERE token_hash=$1`, hash[:])
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: a.cfg.CookieSecure, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (a *App) allowLogin(r *http.Request) bool {
	ip := clientIP(r)
	now := time.Now()
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	attempts := a.loginAttempts[ip]
	kept := attempts[:0]
	for _, t := range attempts {
		if now.Sub(t) < 10*time.Minute {
			kept = append(kept, t)
		}
	}
	a.loginAttempts[ip] = kept
	return len(kept) < 8
}

func (a *App) recordLoginFailure(r *http.Request) {
	ip := clientIP(r)
	a.loginMu.Lock()
	a.loginAttempts[ip] = append(a.loginAttempts[ip], time.Now())
	a.loginMu.Unlock()
}

func (a *App) clearLoginAttempts(r *http.Request) {
	a.loginMu.Lock()
	delete(a.loginAttempts, clientIP(r))
	a.loginMu.Unlock()
}

func clientIP(r *http.Request) string {
	// Cloudflare sets this header at the edge. The origin should only accept
	// inbound traffic from Cloudflare so clients cannot spoof this value.
	if forwarded := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); net.ParseIP(forwarded) != nil {
		return forwarded
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
