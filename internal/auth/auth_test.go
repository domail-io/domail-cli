package auth

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func createTestJWT(subject string, expiry time.Time) string {
	claims := jwt.RegisteredClaims{
		Subject:   subject,
		ExpiresAt: jwt.NewNumericDate(expiry),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, _ := token.SignedString([]byte("secret"))
	return s
}

func TestSession_IsExpired(t *testing.T) {
	// Not expired (expires in 10 minutes)
	sess := &Session{
		Expiry: time.Now().Add(10 * time.Minute),
	}
	if sess.IsExpired(DefaultExpirySkew) {
		t.Errorf("expected session not to be expired")
	}

	// Within 60s skew window (expires in 30 seconds) -> should be considered expired
	sessNear := &Session{
		Expiry: time.Now().Add(30 * time.Second),
	}
	if !sessNear.IsExpired(DefaultExpirySkew) {
		t.Errorf("expected session within 60s skew to be considered expired")
	}

	// Already expired (expired 5 minutes ago)
	sessOld := &Session{
		Expiry: time.Now().Add(-5 * time.Minute),
	}
	if !sessOld.IsExpired(DefaultExpirySkew) {
		t.Errorf("expected past session to be expired")
	}
}

func TestSession_ParseJWTClaims(t *testing.T) {
	exp := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	tokenStr := createTestJWT("roman_test", exp)

	claims, err := ParseJWTClaims(tokenStr)
	if err != nil {
		t.Fatalf("ParseJWTClaims failed: %v", err)
	}

	if claims.Subject != "roman_test" {
		t.Errorf("expected subject 'roman_test', got %q", claims.Subject)
	}
	if claims.ExpiresAt == nil || !claims.ExpiresAt.Time.Equal(exp) {
		t.Errorf("expected expiry %v, got %v", exp, claims.ExpiresAt)
	}
}

func TestFileStore_AtomicWriteAndLoad(t *testing.T) {
	tempDir := t.TempDir()
	sessionFile := filepath.Join(tempDir, "subdir", "session.json")
	store := NewFileStoreWithPath(sessionFile)

	exp := time.Now().Add(1 * time.Hour).Truncate(time.Second)
	sess := &Session{
		Version:     CurrentSessionVersion,
		Endpoint:    "https://example.cloud.domail.io",
		Username:    "testuser",
		TokenType:   "Bearer",
		AccessToken: "fake-jwt-token-12345",
		Expiry:      exp,
		WSUsername:  "ws",
		WSPassword:  "wspassword123",
	}

	// 1. Save
	if err := store.Save(sess); err != nil {
		t.Fatalf("store.Save failed: %v", err)
	}

	// 2. Verify file exists
	info, err := os.Stat(sessionFile)
	if err != nil {
		t.Fatalf("session file not found: %v", err)
	}

	if runtime.GOOS != "windows" {
		perm := info.Mode().Perm()
		if perm != 0600 {
			t.Errorf("expected file mode 0600, got %04o", perm)
		}
	}

	// 3. Load
	loaded, err := store.Load("https://example.cloud.domail.io")
	if err != nil {
		t.Fatalf("store.Load failed: %v", err)
	}

	if loaded.Username != "testuser" {
		t.Errorf("expected username 'testuser', got %q", loaded.Username)
	}
	if loaded.AccessToken != "fake-jwt-token-12345" {
		t.Errorf("expected token 'fake-jwt-token-12345', got %q", loaded.AccessToken)
	}
	if loaded.WSUsername != "ws" || loaded.WSPassword != "wspassword123" {
		t.Errorf("expected WS credentials loaded, got %s / %s", loaded.WSUsername, loaded.WSPassword)
	}

	// 4. Delete
	if err := store.Delete("https://example.cloud.domail.io"); err != nil {
		t.Fatalf("store.Delete failed: %v", err)
	}

	_, err = store.Load("https://example.cloud.domail.io")
	if err == nil {
		t.Errorf("expected ErrSessionNotFound after delete, got nil error")
	}
}

func TestFileStore_InsecurePermissionsPOSIX(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping POSIX file permission check on Windows")
	}

	tempDir := t.TempDir()
	sessionFile := filepath.Join(tempDir, "session.json")
	store := NewFileStoreWithPath(sessionFile)

	sess := &Session{
		Endpoint:    "https://example.com",
		AccessToken: "token",
	}
	if err := store.Save(sess); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Alter permissions to 0644 (world readable)
	_ = os.Chmod(sessionFile, 0644)

	_, err := store.Load("https://example.com")
	if err == nil {
		t.Fatalf("expected ErrInsecurePermissions for mode 0644, got nil")
	}
}

func TestSafePersistingTokenSource_SingleFlight(t *testing.T) {
	tempDir := t.TempDir()
	store := NewFileStoreWithPath(filepath.Join(tempDir, "session.json"))

	var refreshCount int32
	refresher := func(ctx context.Context, current *Session) (*Session, error) {
		atomic.AddInt32(&refreshCount, 1)
		time.Sleep(50 * time.Millisecond) // simulate network delay
		return &Session{
			Endpoint:    "https://example.com",
			Username:    "refreshed_user",
			AccessToken: "new-access-token",
			Expiry:      time.Now().Add(1 * time.Hour),
		}, nil
	}

	// Expired session
	initialSession := &Session{
		Endpoint:    "https://example.com",
		AccessToken: "old-expired-token",
		Expiry:      time.Now().Add(-10 * time.Minute),
	}

	ts := NewSafePersistingTokenSource(initialSession, store, refresher)

	// Launch 10 concurrent requests to GetToken
	const callers = 10
	var wg sync.WaitGroup
	tokens := make([]string, callers)

	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tok, err := ts.GetToken(context.Background())
			if err != nil {
				t.Errorf("caller %d failed: %v", idx, err)
				return
			}
			tokens[idx] = tok
		}(i)
	}

	wg.Wait()

	// Verify that singleflight coalesced all calls so refresher was called exactly ONCE
	if count := atomic.LoadInt32(&refreshCount); count != 1 {
		t.Errorf("expected refresher to be called exactly 1 time, called %d times", count)
	}

	for i, tok := range tokens {
		if tok != "new-access-token" {
			t.Errorf("caller %d got token %q, expected 'new-access-token'", i, tok)
		}
	}

	// Verify renewed token was saved to persistent store
	saved, err := store.Load("https://example.com")
	if err != nil {
		t.Fatalf("failed to load saved session from store: %v", err)
	}
	if saved.AccessToken != "new-access-token" {
		t.Errorf("expected saved token 'new-access-token', got %q", saved.AccessToken)
	}
}
