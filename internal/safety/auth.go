package safety

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/edgeagent/gateway/internal/domain"
)

// AuthProvider validates credentials and extracts caller identity.
type AuthProvider interface {
	Validate(ctx context.Context, token string) (*domain.CallerInfo, error)
}

// JWTProvider validates JWT tokens using HMAC-SHA256.
type JWTProvider struct {
	secret     []byte
	issuer     string
	expiration time.Duration
}

// NewJWTProvider creates a JWT auth provider.
func NewJWTProvider(secret string, issuer string, expiration time.Duration) *JWTProvider {
	return &JWTProvider{
		secret:     []byte(secret),
		issuer:     issuer,
		expiration: expiration,
	}
}

// edgeagentClaims defines the JWT claims for EdgeAgent tokens.
type edgeagentClaims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

// Validate parses and validates a JWT token, returning caller info.
func (j *JWTProvider) Validate(ctx context.Context, tokenString string) (*domain.CallerInfo, error) {
	if tokenString == "" {
		return nil, domain.ErrAuthInvalid
	}

	token, err := jwt.ParseWithClaims(tokenString, &edgeagentClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return j.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrAuthInvalid, err)
	}

	claims, ok := token.Claims.(*edgeagentClaims)
	if !ok || !token.Valid {
		return nil, domain.ErrAuthInvalid
	}

	if j.issuer != "" {
		iss, _ := claims.GetIssuer()
		if iss != j.issuer {
			return nil, fmt.Errorf("%w: invalid issuer", domain.ErrAuthInvalid)
		}
	}

	sub, _ := claims.GetSubject()
	if sub == "" {
		sub = "unknown"
	}

	role := claims.Role
	if role == "" {
		role = "viewer"
	}

	return &domain.CallerInfo{
		Identity: sub,
		Role:     role,
		Source:   "http",
	}, nil
}

// GenerateToken creates a new JWT token for a subject with a given role.
func (j *JWTProvider) GenerateToken(subject, role string) (string, error) {
	now := time.Now()
	claims := edgeagentClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   subject,
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.expiration)),
		},
		Role: role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secret)
}

// APIKeyProvider validates API keys.
type APIKeyProvider struct {
	keys map[string]*APIKeyEntry
}

// APIKeyEntry represents a stored API key.
type APIKeyEntry struct {
	Name      string
	Role      string
	KeyHash   string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

// NewAPIKeyProvider creates an API key auth provider.
func NewAPIKeyProvider() *APIKeyProvider {
	return &APIKeyProvider{
		keys: make(map[string]*APIKeyEntry),
	}
}

// AddKey registers a new API key.
func (a *APIKeyProvider) AddKey(name, role, key string, expiresAt *time.Time) {
	hash := hashKey(key)
	a.keys[hash] = &APIKeyEntry{
		Name:      name,
		Role:      role,
		KeyHash:   hash,
		CreatedAt: time.Now(),
		ExpiresAt: expiresAt,
	}
}

// Validate checks an API key and returns caller info.
func (a *APIKeyProvider) Validate(ctx context.Context, token string) (*domain.CallerInfo, error) {
	hash := hashKey(token)
	entry, ok := a.keys[hash]
	if !ok {
		return nil, domain.ErrAuthInvalid
	}
	if entry.ExpiresAt != nil && time.Now().After(*entry.ExpiresAt) {
		return nil, domain.ErrAuthExpired
	}
	return &domain.CallerInfo{
		Identity: entry.Name,
		Role:     entry.Role,
		Source:   "http",
	}, nil
}

func hashKey(key string) string {
	h := sha256.Sum256([]byte(key))
	return hex.EncodeToString(h[:])
}

// StdioAuth returns admin caller info for local stdio connections.
func StdioAuth(defaultRole string) *domain.CallerInfo {
	if defaultRole == "" {
		defaultRole = "admin"
	}
	return &domain.CallerInfo{
		Identity: "local",
		Role:     defaultRole,
		Source:   "stdio",
	}
}

// CompositeProvider tries multiple providers in order.
type CompositeProvider struct {
	providers []AuthProvider
}

// NewCompositeProvider creates a provider that tries each provider in sequence.
func NewCompositeProvider(providers ...AuthProvider) *CompositeProvider {
	return &CompositeProvider{providers: providers}
}

// Validate tries each provider until one succeeds.
func (c *CompositeProvider) Validate(ctx context.Context, token string) (*domain.CallerInfo, error) {
	for _, p := range c.providers {
		caller, err := p.Validate(ctx, token)
		if err == nil {
			return caller, nil
		}
	}
	return nil, fmt.Errorf("all auth providers failed: %w", domain.ErrAuthInvalid)
}
