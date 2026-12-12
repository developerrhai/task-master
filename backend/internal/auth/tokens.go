package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
	issuer     = "rhai-taskmanager"
)

type Claims struct {
	CompanyID uuid.UUID `json:"cid"` // zero for platform admins
	SessionID uuid.UUID `json:"sid"`
	UserID    uuid.UUID `json:"-"`
	jwt.RegisteredClaims
}

type Tokens struct{ key []byte }

func NewTokens(secret []byte) *Tokens { return &Tokens{key: secret} }

// Access signs a 15 minute access token.
func (t *Tokens) Access(userID, companyID, sessionID uuid.UUID) (string, error) {
	now := time.Now()
	c := Claims{CompanyID: companyID, SessionID: sessionID, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: issuer, Subject: userID.String(),
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(AccessTTL)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.key)
}

func (t *Tokens) ParseAccess(raw string) (Claims, error) {
	var c Claims
	_, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return t.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(issuer), jwt.WithExpirationRequired())
	if err != nil {
		return c, err
	}
	c.UserID, err = uuid.Parse(c.Subject)
	return c, err
}

// NewSecret returns a random URL-safe secret for refresh tokens.
func NewSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashSecret is what is stored for a high-entropy secret.
func HashSecret(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
