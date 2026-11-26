package auth

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	KeyringServiceName = "domail"
	TierKeyring        = "Native OS Keyring"
	TierFile           = "Hardened File Storage"
)

// Store defines the interface for persisting and retrieving authentication sessions
type Store interface {
	Save(session *Session) error
	Load(endpoint string) (*Session, error)
	Delete(endpoint string) error
	Tier() string
}

// NormalizeEndpoint normalizes an endpoint URL to use as a consistent key
func NormalizeEndpoint(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return strings.TrimRight(strings.ToLower(raw), "/")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Host)
	path := strings.TrimRight(u.Path, "/")
	return fmt.Sprintf("%s://%s%s", scheme, host, path)
}

// KeyringStore persists sessions in the OS credential vault (Keychain, WinCred, Secret Service)
type KeyringStore struct{}

func NewKeyringStore() *KeyringStore {
	return &KeyringStore{}
}

func (k *KeyringStore) Tier() string {
	switch runtime.GOOS {
	case "windows":
		return "Native OS Keyring (Windows Credential Manager)"
	case "darwin":
		return "Native OS Keyring (macOS Keychain Services)"
	default:
		return "Native OS Keyring (Linux Secret Service)"
	}
}

func (k *KeyringStore) Save(session *Session) error {
	if session == nil {
		return errors.New("cannot save nil session")
	}
	key := NormalizeEndpoint(session.Endpoint)
	if key == "" {
		key = "default"
	}

	data, err := session.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize session for keyring: %w", err)
	}

	if err := keyring.Set(KeyringServiceName, key, string(data)); err != nil {
		return fmt.Errorf("keyring save failed: %w", err)
	}
	return nil
}

func (k *KeyringStore) Load(endpoint string) (*Session, error) {
	key := NormalizeEndpoint(endpoint)
	if key == "" {
		key = "default"
	}

	val, err := keyring.Get(KeyringServiceName, key)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("keyring load failed: %w", err)
	}

	return FromJSON([]byte(val))
}

func (k *KeyringStore) Delete(endpoint string) error {
	key := NormalizeEndpoint(endpoint)
	if key == "" {
		key = "default"
	}

	err := keyring.Delete(KeyringServiceName, key)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("keyring delete failed: %w", err)
	}
	return nil
}

// FileStore persists sessions in an XDG-compliant, permission-restricted file ($XDG_CONFIG_HOME/domail/session.json)
type FileStore struct {
	filePath string
}

func NewFileStore() (*FileStore, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		if runtime.GOOS == "windows" {
			appData := os.Getenv("APPDATA")
			if appData != "" {
				configDir = appData
			}
		}
		if configDir == "" {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("failed to resolve user home directory: %w", err)
			}
			configDir = filepath.Join(homeDir, ".config")
		}
	}
	targetDir := filepath.Join(configDir, "domail")
	return &FileStore{filePath: filepath.Join(targetDir, "session.json")}, nil
}

func NewFileStoreWithPath(path string) *FileStore {
	return &FileStore{filePath: path}
}

func (f *FileStore) FilePath() string {
	return f.filePath
}

func (f *FileStore) Tier() string {
	return fmt.Sprintf("Hardened File Storage (%s)", f.filePath)
}

func (f *FileStore) Save(session *Session) error {
	if session == nil {
		return errors.New("cannot save nil session")
	}
	dir := filepath.Dir(f.filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create session directory: %w", err)
	}

	data, err := session.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize session: %w", err)
	}

	tempFile := fmt.Sprintf("%s.tmp.%d", f.filePath, os.Getpid())
	tmpF, err := os.OpenFile(tempFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to open atomic temp file: %w", err)
	}

	if _, err := tmpF.Write(data); err != nil {
		_ = tmpF.Close()
		_ = os.Remove(tempFile)
		return fmt.Errorf("failed writing session state: %w", err)
	}
	if err := tmpF.Sync(); err != nil {
		_ = tmpF.Close()
		_ = os.Remove(tempFile)
		return fmt.Errorf("failed syncing session state to disk: %w", err)
	}
	_ = tmpF.Close()

	if err := os.Rename(tempFile, f.filePath); err != nil {
		_ = os.Remove(tempFile)
		return fmt.Errorf("failed committing atomic session file: %w", err)
	}
	return nil
}

func (f *FileStore) Load(endpoint string) (*Session, error) {
	info, err := os.Stat(f.filePath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, ErrSessionNotFound
		}
		return nil, fmt.Errorf("failed stating session file: %w", err)
	}

	// POSIX permission validation: Reject access if group or others have any permissions (must be 0600 or stricter)
	if runtime.GOOS != "windows" {
		perm := info.Mode().Perm()
		if perm&0077 != 0 {
			return nil, fmt.Errorf("%w: %s has mode %04o, must be 0600 or stricter", ErrInsecurePermissions, f.filePath, perm)
		}
	}

	data, err := os.ReadFile(f.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed reading session file: %w", err)
	}

	sess, err := FromJSON(data)
	if err != nil {
		return nil, err
	}

	// If endpoint filter is provided, ensure it matches
	if endpoint != "" {
		reqKey := NormalizeEndpoint(endpoint)
		sessKey := NormalizeEndpoint(sess.Endpoint)
		if sessKey != "" && reqKey != "" && sessKey != reqKey {
			return nil, fmt.Errorf("%w: active session is for %s, requested %s", ErrSessionNotFound, sess.Endpoint, endpoint)
		}
	}

	return sess, nil
}

func (f *FileStore) Delete(endpoint string) error {
	if _, err := os.Stat(f.filePath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return os.Remove(f.filePath)
}

// TieredStore coordinates between Tier 1 (Keyring) and Tier 2 (FileStore)
type TieredStore struct {
	keyring    *KeyringStore
	file       *FileStore
	activeTier string
}

func NewTieredStore() (*TieredStore, error) {
	fileStore, err := NewFileStore()
	if err != nil {
		return nil, err
	}

	return &TieredStore{
		keyring:    NewKeyringStore(),
		file:       fileStore,
		activeTier: TierKeyring,
	}, nil
}

func (t *TieredStore) Tier() string {
	if t.activeTier == TierFile {
		return t.file.Tier()
	}
	return t.keyring.Tier()
}

func (t *TieredStore) Save(session *Session) error {
	// Attempt Tier 1: Keyring
	err := t.keyring.Save(session)
	if err == nil {
		t.activeTier = TierKeyring
		// Also mirror to file storage for fallback resilience
		_ = t.file.Save(session)
		return nil
	}

	// Fallback to Tier 2: FileStore
	fileErr := t.file.Save(session)
	if fileErr == nil {
		t.activeTier = TierFile
		return nil
	}

	return fmt.Errorf("failed saving to keyring (%v) and file store (%w)", err, fileErr)
}

func (t *TieredStore) Load(endpoint string) (*Session, error) {
	// 1. Try Keyring first
	sess, err := t.keyring.Load(endpoint)
	if err == nil && sess != nil {
		t.activeTier = TierKeyring
		return sess, nil
	}

	// 2. Fallback to FileStore
	sess, fileErr := t.file.Load(endpoint)
	if fileErr == nil && sess != nil {
		t.activeTier = TierFile
		return sess, nil
	}

	return nil, ErrSessionNotFound
}

func (t *TieredStore) Delete(endpoint string) error {
	err1 := t.keyring.Delete(endpoint)
	err2 := t.file.Delete(endpoint)

	if err1 != nil && err2 != nil && !errors.Is(err1, ErrSessionNotFound) && !errors.Is(err2, ErrSessionNotFound) {
		return fmt.Errorf("failed to delete from keyring (%v) and file (%v)", err1, err2)
	}
	return nil
}
