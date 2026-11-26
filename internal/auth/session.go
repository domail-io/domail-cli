package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	CurrentSessionVersion = 1
	DefaultExpirySkew     = 60 * time.Second
)

var (
	ErrSessionNotFound     = errors.New("authentication session not found")
	ErrInsecurePermissions = errors.New("security violation: session file permissions are too open")
	ErrTokenExpired        = errors.New("authentication token has expired")
)

// Session holds the persisted authentication state and credentials for Domail
type Session struct {
	Version      int       `json:"version"`
	Endpoint     string    `json:"endpoint"`
	Username     string    `json:"username"`
	TokenType    string    `json:"token_type"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry"`
	UpdatedAt    time.Time `json:"updated_at"`

	// Ingestion REST credentials (stored safely in local secure storage)
	WSUsername string `json:"ws_username,omitempty"`
	WSPassword string `json:"ws_password,omitempty"`
}

// IsExpired checks if the access token is expired or within the safety skew boundary
func (s *Session) IsExpired(skew time.Duration) bool {
	if s.Expiry.IsZero() {
		return false
	}
	if skew <= 0 {
		skew = DefaultExpirySkew
	}
	// Expired if current time >= expiry - skew
	return time.Now().Add(skew).After(s.Expiry)
}

// ParseJWTClaims extracts registered claims (exp, sub, iat) from an unverified JWT string
func ParseJWTClaims(tokenStr string) (*jwt.RegisteredClaims, error) {
	parser := jwt.NewParser()
	var claims jwt.RegisteredClaims

	_, _, err := parser.ParseUnverified(tokenStr, &claims)
	if err != nil {
		return nil, fmt.Errorf("failed to parse unverified JWT claims: %w", err)
	}

	return &claims, nil
}

// NewSession creates an initialized Session from token and optional credentials
func NewSession(endpoint, username, token string) (*Session, error) {
	sess := &Session{
		Version:     CurrentSessionVersion,
		Endpoint:    endpoint,
		Username:    username,
		TokenType:   "Bearer",
		AccessToken: token,
		UpdatedAt:   time.Now().UTC(),
	}

	if claims, err := ParseJWTClaims(token); err == nil && claims != nil {
		if claims.ExpiresAt != nil {
			sess.Expiry = claims.ExpiresAt.Time
		}
		if sess.Username == "" && claims.Subject != "" {
			sess.Username = claims.Subject
		}
	}

	return sess, nil
}

// ToJSON serializes the session to indented JSON bytes
func (s *Session) ToJSON() ([]byte, error) {
	return json.MarshalIndent(s, "", "  ")
}

// FromJSON deserializes JSON bytes into a Session
func FromJSON(data []byte) (*Session, error) {
	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session JSON: %w", err)
	}
	return &sess, nil
}
