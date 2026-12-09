package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const cookieName = "mw_session"

type Session struct {
	UserID         int64
	SessionVersion int
	Expires        time.Time
}

type Manager struct {
	Secret []byte
	TTL    time.Duration
}

// NewManager creates a session manager. The secret must be stable for the
// lifetime of existing sessions; changing it invalidates every session.
func NewManager(secret string) (*Manager, error) {
	if len(secret) < 16 {
		return nil, errors.New("SESSION_SECRET must be at least 16 characters")
	}
	return &Manager{Secret: []byte(secret), TTL: 12 * time.Hour}, nil
}

// HashPassword produces the bcrypt representation stored for a user account.
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

// CheckPassword verifies a plaintext password without exposing bcrypt errors to
// callers, which keeps login failures indistinguishable.
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// HashToken derives the database-safe lookup value for a public token.
func HashToken(pepper, token string) string {
	sum := sha256.Sum256([]byte(pepper + "|" + token))
	return hex.EncodeToString(sum[:])
}

// NewToken creates an unguessable URL-safe token for a publication or QR code.
func NewToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (m *Manager) SetSession(w http.ResponseWriter, userID int64, sv int) error {
	return m.SetSessionForRequest(w, nil, userID, sv)
}

func (m *Manager) SetSessionForRequest(w http.ResponseWriter, r *http.Request, userID int64, sv int) error {
	exp := time.Now().Add(m.TTL)
	payload := fmt.Sprintf("%d:%d:%d", userID, sv, exp.Unix())
	mac := hmac.New(sha256.New, m.Secret)
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	val := base64.RawURLEncoding.EncodeToString([]byte(payload + "." + sig))
	secure := r != nil && (r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"))
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    val,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  exp,
	})
	return nil
}

func (m *Manager) ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

func (m *Manager) SessionFromRequest(r *http.Request) (*Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return nil, nil
	}
	parts := strings.Split(string(raw), ".")
	if len(parts) != 2 {
		return nil, nil
	}
	payload, sig := parts[0], parts[1]
	mac := hmac.New(sha256.New, m.Secret)
	mac.Write([]byte(payload))
	expect := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expect), []byte(sig)) {
		return nil, nil
	}
	fields := strings.Split(payload, ":")
	if len(fields) != 3 {
		return nil, nil
	}
	uid, _ := strconv.ParseInt(fields[0], 10, 64)
	sv, _ := strconv.Atoi(fields[1])
	expUnix, _ := strconv.ParseInt(fields[2], 10, 64)
	exp := time.Unix(expUnix, 0)
	if time.Now().After(exp) {
		return nil, nil
	}
	return &Session{UserID: uid, SessionVersion: sv, Expires: exp}, nil
}
