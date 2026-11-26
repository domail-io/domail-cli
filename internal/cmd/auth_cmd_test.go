package cmd

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/domail-io/domail-cli/internal/auth"
)

type memoryStore struct {
	sessions map[string]*auth.Session
}

func newMemoryStore() *memoryStore {
	return &memoryStore{sessions: make(map[string]*auth.Session)}
}

func (m *memoryStore) Save(s *auth.Session) error {
	m.sessions[auth.NormalizeEndpoint(s.Endpoint)] = s
	return nil
}

func (m *memoryStore) Load(endpoint string) (*auth.Session, error) {
	s, ok := m.sessions[auth.NormalizeEndpoint(endpoint)]
	if !ok {
		return nil, auth.ErrSessionNotFound
	}
	return s, nil
}

func (m *memoryStore) Delete(endpoint string) error {
	delete(m.sessions, auth.NormalizeEndpoint(endpoint))
	return nil
}

func (m *memoryStore) Tier() string {
	return "Mock In-Memory Store"
}

func TestAuthStatus_Unauthenticated(t *testing.T) {
	ResetFlags()
	store := newMemoryStore()
	SetStore(store)

	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--url", "https://example.cloud.domail.io", "auth", "status"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("auth status failed: %v", err)
	}
}

func TestAuthStatus_Authenticated(t *testing.T) {
	ResetFlags()
	store := newMemoryStore()
	store.Save(&auth.Session{
		Endpoint:    "https://example.cloud.domail.io",
		Username:    "testuser",
		AccessToken: "jwt-token-12345",
		Expiry:      time.Now().Add(24 * time.Hour),
		WSUsername:  "ws",
	})
	SetStore(store)

	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--url", "https://example.cloud.domail.io", "auth", "status"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("auth status failed: %v", err)
	}
}

func TestLogout_Command(t *testing.T) {
	ResetFlags()
	store := newMemoryStore()
	store.Save(&auth.Session{
		Endpoint:    "https://example.cloud.domail.io",
		Username:    "testuser",
		AccessToken: "jwt-token-12345",
	})
	SetStore(store)

	cmd := NewRootCmd()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetArgs([]string{"--url", "https://example.cloud.domail.io", "logout"})

	if err := cmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("logout failed: %v", err)
	}

	_, err := store.Load("https://example.cloud.domail.io")
	if err == nil {
		t.Errorf("expected session to be deleted, found session in store")
	}
}

func TestPasswordFlagDeprecationWarning(t *testing.T) {
	ResetFlags()
	cmd := NewRootCmd()

	// Capture stderr
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	cmd.SetArgs([]string{"status", "--password", "dummyPass"})
	_ = cmd.ExecuteContext(context.Background())

	_ = w.Close()
	os.Stderr = oldStderr

	var out bytes.Buffer
	_, _ = out.ReadFrom(r)
	str := out.String()

	if !strings.Contains(str, "Warning: Passing secrets via --password command-line flag is deprecated") {
		t.Errorf("expected deprecation warning on stderr, got %q", str)
	}
}
