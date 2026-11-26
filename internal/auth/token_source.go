package auth

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// SessionRefresher is a callback function to refresh or re-authenticate an expired session
type SessionRefresher func(ctx context.Context, current *Session) (*Session, error)

// SafePersistingTokenSource coordinates thread-safe token retrieval, expiration checking,
// and coalesced background token renewal using singleflight.
type SafePersistingTokenSource struct {
	mu          sync.RWMutex
	session     *Session
	store       Store
	refresher   SessionRefresher
	flightGroup singleflight.Group
}

// NewSafePersistingTokenSource creates a new token source backed by a persistent store
func NewSafePersistingTokenSource(session *Session, store Store, refresher SessionRefresher) *SafePersistingTokenSource {
	return &SafePersistingTokenSource{
		session:   session,
		store:     store,
		refresher: refresher,
	}
}

// GetToken returns a valid access token, performing a synchronized refresh if expired
func (s *SafePersistingTokenSource) GetToken(ctx context.Context) (string, error) {
	s.mu.RLock()
	if s.session != nil && s.session.AccessToken != "" && !s.session.IsExpired(DefaultExpirySkew) {
		tok := s.session.AccessToken
		s.mu.RUnlock()
		return tok, nil
	}
	s.mu.RUnlock()

	// If no refresher is configured, we cannot renew automatically
	if s.refresher == nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		if s.session != nil && s.session.AccessToken != "" {
			if s.session.IsExpired(0) {
				return "", ErrTokenExpired
			}
			return s.session.AccessToken, nil
		}
		return "", ErrSessionNotFound
	}

	// Coalesce parallel refresh executions across concurrent goroutines
	result, err, _ := s.flightGroup.Do("refresh_token_lock", func() (interface{}, error) {
		s.mu.Lock()
		defer s.mu.Unlock()

		// Re-verify freshness under exclusive lock to handle race conditions
		if s.session != nil && s.session.AccessToken != "" && !s.session.IsExpired(DefaultExpirySkew) {
			return s.session.AccessToken, nil
		}

		freshSession, err := s.refresher(ctx, s.session)
		if err != nil {
			return "", fmt.Errorf("token refresh failed: %w", err)
		}

		if freshSession == nil || freshSession.AccessToken == "" {
			return "", fmt.Errorf("refresher returned empty access token")
		}

		freshSession.UpdatedAt = time.Now().UTC()
		s.session = freshSession

		// Persist the renewed token to store
		if s.store != nil {
			if err := s.store.Save(freshSession); err != nil {
				// Non-fatal warning to Stderr
				fmt.Fprintf(os.Stderr, "Warning: failed to commit renewed session to persistent storage: %v\n", err)
			}
		}

		return freshSession.AccessToken, nil
	})

	if err != nil {
		return "", err
	}
	return result.(string), nil
}

// CurrentSession returns a shallow copy of the active in-memory session
func (s *SafePersistingTokenSource) CurrentSession() *Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.session == nil {
		return nil
	}
	cp := *s.session
	return &cp
}
