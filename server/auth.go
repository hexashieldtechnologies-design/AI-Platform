package server

import (
	"context"
	"crypto/sha256"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/mail"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Autumn-27/artex/db"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	jwtKeyFilename = "jwt.key"
	authPassKey    = "auth.password_hash"
	jwtTTL         = 7 * 24 * time.Hour
	keyChars       = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// The lower bound matches the setup page's frontend validation — validation that
	// lives only in the frontend is as good as none: hitting the API directly bypasses
	// it. The upper bound is bcrypt's hard limit: past 72 bytes GenerateFromPassword returns ErrPasswordTooLong; rejecting early beats a cryptic "password encryption failed".
	minPasswordRunes = 8
	maxPasswordBytes = 72
)

// errDataSourceUnavailable is the uniform reply when a password-related read fails.
// These handlers must never mistake a failed read for "not set": authInit once let an
// unauthenticated request through on a database error, overwriting the admin password.
const errDataSourceUnavailable = "Data source temporarily unavailable, please retry later"

// validatePassword returns an empty string when passing, otherwise a reason ready to show the user.
func validatePassword(pw string) string {
	if utf8.RuneCountInString(pw) < minPasswordRunes {
		return fmt.Sprintf("Password must be at least %d characters", minPasswordRunes)
	}
	if len(pw) > maxPasswordBytes {
		return fmt.Sprintf("Password must not exceed %d bytes", maxPasswordBytes)
	}
	return ""
}

// loadOrCreateJWTKey reads the 32-byte signing key from keyDir/jwt.key. keyDir is
// the project base dir (next to the executable), NOT the browsable workspace root
// (dataDir) — the signing key must never be listable/downloadable via the file
// manager. Legacy installs kept it at dataDir/jwt.key; if present there and not yet
// at the new location, it is migrated (key preserved, so sessions stay valid) and
// the old file removed so it disappears from the workspace. On first run a random
// key is generated and persisted.
func loadOrCreateJWTKey(keyDir, dataDir string) ([]byte, error) {
	path := filepath.Join(keyDir, jwtKeyFilename)
	// one-time migration out of the old in-workspace location.
	if legacy := filepath.Join(dataDir, jwtKeyFilename); legacy != path {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			if data, rerr := os.ReadFile(legacy); rerr == nil {
				if werr := os.WriteFile(path, data, 0o600); werr == nil {
					_ = os.Remove(legacy)
					log.Printf("[auth] JWT key migrated from %s to %s (moved out of the browsable workspace)", legacy, path)
				}
			}
		}
	}
	if data, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(data))) >= 32 {
		return []byte(strings.TrimSpace(string(data))), nil
	}
	buf := make([]byte, 32)
	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(keyChars))))
		if err != nil {
			return nil, fmt.Errorf("generate jwt key: %w", err)
		}
		buf[i] = keyChars[n.Int64()]
	}
	if err := os.WriteFile(path, buf, 0600); err != nil {
		return nil, fmt.Errorf("write jwt key: %w", err)
	}
	log.Printf("[auth] new JWT key written to %s", path)
	return buf, nil
}

type appClaims struct {
	Role   string `json:"role"`
	Name   string `json:"name,omitempty"`
	Email  string `json:"email,omitempty"`
	Avatar string `json:"avatar,omitempty"`
	jwt.RegisteredClaims
}

type authIdentity struct {
	Subject string
	Role    string
	Name    string
	Email   string
	Avatar  string
}

type authIdentityContextKey struct{}

func identityFromRequest(r *http.Request) authIdentity {
	identity, _ := r.Context().Value(authIdentityContextKey{}).(authIdentity)
	return identity
}

func signJWT(key []byte) (string, error) {
	return signJWTForIdentity(key, authIdentity{Subject: "ARTEX", Role: "admin", Name: "Lead AI"})
}

func signJWTForIdentity(key []byte, identity authIdentity) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, appClaims{
		Role: identity.Role, Name: identity.Name, Email: identity.Email, Avatar: identity.Avatar,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   identity.Subject,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}).SignedString(key)
}

func parseAppClaims(tokenStr string, key []byte) (*appClaims, bool) {
	claims := &appClaims{}
	t, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return key, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !t.Valid || claims.Subject == "" {
		return nil, false
	}
	// Tokens issued before role claims existed were the single shared operator.
	if claims.Role == "" && claims.Subject == "ARTEX" {
		claims.Role = "admin"
	}
	return claims, true
}

func verifyJWT(tokenStr string, key []byte) bool {
	_, ok := parseAppClaims(tokenStr, key)
	return ok
}

// extractToken reads the JWT from Authorization: Bearer header,
// artex_token cookie, or ?token= query param (for SSE connections).
func extractToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if c, err := r.Cookie("artex_token"); err == nil && c.Value != "" {
		return c.Value
	}
	return r.URL.Query().Get("token")
}

// requireAuth wraps h with JWT validation.
// /api/auth/* and /api/health are exempt.
func (s *Server) requireAuth(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasPrefix(p, "/api/auth/") || p == "/api/health" {
			h.ServeHTTP(w, r)
			return
		}
		tok := extractToken(r)
		if tok == "" {
			writeErr(w, 401, "Unauthorized")
			return
		}
		claims, valid := parseAppClaims(tok, s.jwtKey)
		if !valid {
			writeErr(w, 401, "token is invalid or expired")
			return
		}
		if claims.Role != "admin" && !memberRouteAllowed(r) {
			writeErr(w, http.StatusForbidden, "This account only has access to its private chat")
			return
		}
		identity := authIdentity{Subject: claims.Subject, Role: claims.Role, Name: claims.Name, Email: claims.Email, Avatar: claims.Avatar}
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authIdentityContextKey{}, identity)))
	})
}

func memberRouteAllowed(r *http.Request) bool {
	p := r.URL.Path
	if strings.HasPrefix(p, "/api/conversations") {
		return true // every conversation handler checks owner_id before reading or mutating
	}
	if p == "/api/agents" || p == "/api/chat/profiles" {
		return r.Method == http.MethodGet
	}
	if p == "/api/chat/upload" {
		return r.Method == http.MethodPost
	}
	if strings.HasPrefix(p, "/api/side-questions/") {
		return r.Method == http.MethodGet && strings.HasSuffix(p, "/events") ||
			r.Method == http.MethodPost && strings.HasSuffix(p, "/cancel")
	}
	return false
}

// GET /api/auth/status — reports workspace setup and Google OAuth readiness.
// A read failure must answer 503, not initialized:false: on initialized:false the
// frontend ships the user to /setup to set a password (login/page.tsx); wrapping a
// database outage in a 200 pushes the user toward overwriting the existing password.
func (s *Server) authStatus(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	hash, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	writeJSON(w, 200, map[string]any{"initialized": hash != "", "google_enabled": googleOAuthConfigured()})
}

// POST /api/auth/init — sets the password for the first time; rejected if already set.
func (s *Server) authInit(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	existing, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if existing != "" {
		writeErr(w, 403, "Password is already set")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil || req.Password == "" {
		writeErr(w, 400, "Password cannot be empty")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Password encryption failed")
		return
	}
	// INSERT ... ON CONFLICT DO NOTHING instead of an upsert: the GetSetting above is
	// only a fast-fail path; the real "first-set-only" guarantee rests on the primary
	// key. bcrypt runs tens of milliseconds, another request may set the password meanwhile, and the read check itself can fail under an outage.
	inserted, err := pg.InsertSettingIfAbsent(authPassKey, string(hash))
	if err != nil {
		writeErr(w, 500, "Save failed: "+err.Error())
		return
	}
	if !inserted {
		writeErr(w, 403, "Password is already set")
		return
	}
	tok, err := signJWT(s.jwtKey)
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok})
}

// POST /api/auth/change-password — changes the admin password. Requires a valid
// token (this route is under /api/auth/* which requireAuth exempts, so the token
// is validated here) AND the current password.
func (s *Server) authChangePassword(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	claims, valid := parseAppClaims(extractToken(r), s.jwtKey)
	if !valid || claims.Role != "admin" {
		writeErr(w, 401, "Unauthorized")
		return
	}
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	if req.NewPassword == "" {
		writeErr(w, 400, "New password cannot be empty")
		return
	}
	if msg := validatePassword(req.NewPassword); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, ok, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if !ok || hash == "" {
		writeErr(w, 403, "Password not initialized; set a password first")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.OldPassword)); err != nil {
		writeErr(w, 401, "Current password is wrong")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Password encryption failed")
		return
	}
	if err := pg.SetSetting(authPassKey, string(newHash)); err != nil {
		writeErr(w, 500, "Save failed: "+err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// POST /api/auth/login — validates username/password and returns a JWT.
func (s *Server) authLogin(w http.ResponseWriter, r *http.Request) {
	if !allowAuthAttempt(r, "login", 12, time.Minute) {
		writeErr(w, http.StatusTooManyRequests, "Too many sign-in attempts. Please wait a minute and try again.")
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "Invalid request format")
		return
	}
	var identity authIdentity
	if strings.EqualFold(strings.TrimSpace(req.Username), "ARTEX") {
		hash, ok, err := pg.GetSetting(authPassKey)
		if err != nil {
			writeErr(w, 503, errDataSourceUnavailable)
			return
		}
		if !ok || hash == "" {
			writeErr(w, 403, "Workspace password not initialized; complete setup first")
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
			writeErr(w, 401, "Incorrect email or password")
			return
		}
		identity = authIdentity{Subject: "ARTEX", Role: "admin", Name: "Lead AI"}
	} else {
		email, ok := normalizeEmail(req.Username)
		if !ok {
			writeErr(w, 401, "Incorrect email or password")
			return
		}
		user, err := pg.AuthUserByEmail(email)
		if err != nil {
			writeErr(w, 503, errDataSourceUnavailable)
			return
		}
		if user == nil || user.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
			writeErr(w, 401, "Incorrect email or password")
			return
		}
		identity = authIdentity{Subject: authUserSubject(user), Role: "member", Name: user.DisplayName, Email: user.Email, Avatar: user.AvatarURL}
	}
	tok, err := signJWTForIdentity(s.jwtKey, identity)
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok})
}

type authRateBucket struct {
	count int
	until time.Time
}

var authRateState = struct {
	sync.Mutex
	buckets map[string]authRateBucket
}{buckets: make(map[string]authRateBucket)}

func allowAuthAttempt(r *http.Request, action string, limit int, window time.Duration) bool {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || ip == "" {
		ip = r.RemoteAddr
	}
	key := action + ":" + ip
	now := time.Now()
	authRateState.Lock()
	defer authRateState.Unlock()
	for oldKey, bucket := range authRateState.buckets {
		if now.After(bucket.until) {
			delete(authRateState.buckets, oldKey)
		}
	}
	bucket := authRateState.buckets[key]
	if now.After(bucket.until) {
		bucket = authRateBucket{until: now.Add(window)}
	}
	if bucket.count >= limit {
		authRateState.buckets[key] = bucket
		return false
	}
	bucket.count++
	authRateState.buckets[key] = bucket
	return true
}

func normalizeEmail(value string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(value))
	if email == "" || len(email) > 254 {
		return "", false
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed == nil {
		return "", false
	}
	return email, strings.EqualFold(parsed.Address, email) && strings.Contains(email, "@")
}

func authUserName(email, requested string) string {
	name := strings.TrimSpace(requested)
	if name == "" {
		name = strings.SplitN(email, "@", 2)[0]
	}
	if utf8.RuneCountInString(name) > 80 {
		name = string([]rune(name)[:80])
	}
	return name
}

func authUserSubject(user *db.AuthUser) string {
	return fmt.Sprintf("lead-user:%d", user.ID)
}

func (s *Server) authSignup(w http.ResponseWriter, r *http.Request) {
	if !allowAuthAttempt(r, "signup", 6, 15*time.Minute) {
		writeErr(w, http.StatusTooManyRequests, "Too many sign-up attempts. Please wait and try again.")
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	adminHash, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	if adminHash == "" {
		writeErr(w, 403, "Workspace setup must be completed before account sign-up is opened")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "Invalid sign-up details")
		return
	}
	email, ok := normalizeEmail(req.Email)
	if !ok {
		writeErr(w, 400, "Enter a valid email address")
		return
	}
	if msg := validatePassword(req.Password); msg != "" {
		writeErr(w, 400, msg)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, 500, "Password encryption failed")
		return
	}
	user, err := pg.CreateEmailAuthUser(email, authUserName(email, req.Name), string(hash))
	if err != nil {
		if err == db.ErrAuthUserExists {
			writeErr(w, http.StatusConflict, "An account with this email already exists. Sign in instead.")
			return
		}
		writeErr(w, 500, "Account could not be created")
		return
	}
	tok, err := signJWTForIdentity(s.jwtKey, authIdentity{
		Subject: authUserSubject(user), Role: "member", Name: user.DisplayName, Email: user.Email, Avatar: user.AvatarURL,
	})
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": tok})
}

type googleOAuthConfig struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

func currentGoogleOAuthConfig() googleOAuthConfig {
	return googleOAuthConfig{
		clientID:     strings.TrimSpace(os.Getenv("LEAD_AI_GOOGLE_CLIENT_ID")),
		clientSecret: strings.TrimSpace(os.Getenv("LEAD_AI_GOOGLE_CLIENT_SECRET")),
		redirectURL:  strings.TrimSpace(os.Getenv("LEAD_AI_GOOGLE_REDIRECT_URL")),
	}
}

func googleOAuthConfigured() bool {
	cfg := currentGoogleOAuthConfig()
	return cfg.clientID != "" && cfg.clientSecret != "" && cfg.redirectURL != ""
}

func (s *Server) googleAuthStart(w http.ResponseWriter, r *http.Request) {
	cfg := currentGoogleOAuthConfig()
	if cfg.clientID == "" || cfg.clientSecret == "" || cfg.redirectURL == "" {
		http.Error(w, "Google sign-in is not configured", http.StatusServiceUnavailable)
		return
	}
	if !s.workspaceInitialized(w) {
		return
	}
	state, err := randomAuthSecret(32)
	if err != nil {
		http.Error(w, "Could not start Google sign-in", http.StatusInternalServerError)
		return
	}
	verifier, err := randomAuthSecret(48)
	if err != nil {
		http.Error(w, "Could not start Google sign-in", http.StatusInternalServerError)
		return
	}
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	cookie := func(name, value string) {
		http.SetCookie(w, &http.Cookie{
			Name: name, Value: value, Path: "/api/auth/google/callback", MaxAge: 600,
			HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
		})
	}
	cookie("lead_google_state", state)
	cookie("lead_google_verifier", verifier)
	challengeBytes := sha256.Sum256([]byte(verifier))
	query := url.Values{
		"client_id":             {cfg.clientID},
		"redirect_uri":          {cfg.redirectURL},
		"response_type":         {"code"},
		"scope":                 {"openid email profile"},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challengeBytes[:])},
		"code_challenge_method": {"S256"},
		"prompt":                {"select_account"},
	}
	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+query.Encode(), http.StatusFound)
}

func randomAuthSecret(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func (s *Server) workspaceInitialized(w http.ResponseWriter) bool {
	pg := s.pg(w)
	if pg == nil {
		return false
	}
	hash, _, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeErr(w, 503, errDataSourceUnavailable)
		return false
	}
	if hash == "" {
		writeErr(w, 403, "Workspace setup must be completed before account sign-up is opened")
		return false
	}
	return true
}

func (s *Server) googleAuthCallback(w http.ResponseWriter, r *http.Request) {
	redirectFailure := func(reason string) {
		http.Redirect(w, r, "/callback?error="+url.QueryEscape(reason), http.StatusFound)
	}
	cfg := currentGoogleOAuthConfig()
	if !googleOAuthConfigured() {
		redirectFailure("google_not_configured")
		return
	}
	stateCookie, err := r.Cookie("lead_google_state")
	verifierCookie, verifierErr := r.Cookie("lead_google_verifier")
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	clearCookie := func(name string) {
		http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/api/auth/google/callback", MaxAge: -1, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode})
	}
	clearCookie("lead_google_state")
	clearCookie("lead_google_verifier")
	if err != nil || verifierErr != nil || r.URL.Query().Get("state") == "" || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("state")), []byte(stateCookie.Value)) != 1 {
		redirectFailure("google_state_invalid")
		return
	}
	if r.URL.Query().Get("error") != "" || r.URL.Query().Get("code") == "" {
		redirectFailure("google_signin_cancelled")
		return
	}
	if s.m == nil || s.m.pg == nil {
		redirectFailure("workspace_setup_required")
		return
	}
	adminHash, _, dbErr := s.m.pg.GetSetting(authPassKey)
	if dbErr != nil || adminHash == "" {
		redirectFailure("workspace_setup_required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	form := url.Values{
		"code":          {r.URL.Query().Get("code")},
		"client_id":     {cfg.clientID},
		"client_secret": {cfg.clientSecret},
		"redirect_uri":  {cfg.redirectURL},
		"grant_type":    {"authorization_code"},
		"code_verifier": {verifierCookie.Value},
	}
	tokenReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		redirectFailure("google_signin_failed")
		return
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 12 * time.Second}
	tokenResp, err := client.Do(tokenReq)
	if err != nil {
		redirectFailure("google_signin_failed")
		return
	}
	defer tokenResp.Body.Close()
	if tokenResp.StatusCode != http.StatusOK {
		redirectFailure("google_signin_failed")
		return
	}
	var tokenPayload struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
	}
	if err := json.NewDecoder(io.LimitReader(tokenResp.Body, 1<<20)).Decode(&tokenPayload); err != nil || tokenPayload.AccessToken == "" {
		redirectFailure("google_signin_failed")
		return
	}
	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		redirectFailure("google_signin_failed")
		return
	}
	userReq.Header.Set("Authorization", "Bearer "+tokenPayload.AccessToken)
	userResp, err := client.Do(userReq)
	if err != nil {
		redirectFailure("google_signin_failed")
		return
	}
	defer userResp.Body.Close()
	if userResp.StatusCode != http.StatusOK {
		redirectFailure("google_signin_failed")
		return
	}
	var profile struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.NewDecoder(io.LimitReader(userResp.Body, 1<<20)).Decode(&profile); err != nil || !profile.EmailVerified || profile.Sub == "" {
		redirectFailure("google_email_not_verified")
		return
	}
	email, ok := normalizeEmail(profile.Email)
	if !ok {
		redirectFailure("google_email_invalid")
		return
	}
	pg := s.m.pg
	if pg == nil {
		redirectFailure("google_signin_failed")
		return
	}
	user, err := pg.UpsertGoogleAuthUser(profile.Sub, email, authUserName(email, profile.Name), profile.Picture)
	if err != nil || user == nil {
		redirectFailure("google_account_conflict")
		return
	}
	tok, err := signJWTForIdentity(s.jwtKey, authIdentity{
		Subject: authUserSubject(user), Role: "member", Name: user.DisplayName, Email: user.Email, Avatar: user.AvatarURL,
	})
	if err != nil {
		redirectFailure("google_signin_failed")
		return
	}
	http.Redirect(w, r, "/callback#token="+url.QueryEscape(tok), http.StatusFound)
}
