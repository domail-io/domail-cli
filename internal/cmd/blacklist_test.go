package cmd

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domail-io/domail-cli/internal/client"
)

func TestBlacklistListCmd(t *testing.T) {
	scID := int32(124)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/blacklistListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		resp := client.BlacklistListResponse{
			Count: 1,
			Data: []client.BlacklistEntry{
				{
					ID:           12,
					Email:        "unsub@example.com",
					Blocked:      true,
					ScenarioID:   &scID,
					ScenarioName: "DailyNationPolls",
					Reason:       "User opt-out",
					Inserted:     "2026-10-12T14:00:00Z",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	root := NewRootCmd()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)

	root.SetArgs([]string{
		"blacklist", "list",
		"--url", ts.URL,
		"--token", "test-token",
		"--scenario-id", "124",
		"--since", "2026-10-12",
		"--format", "json",
	})

	err := root.Execute()
	if err != nil {
		t.Fatalf("unexpected error executing blacklist list: %v", err)
	}
}

func TestBlacklistCheckCmd_Clean(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := client.BlacklistListResponse{
			Count: 0,
			Data:  []client.BlacklistEntry{},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	root := NewRootCmd()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)

	root.SetArgs([]string{
		"blacklist", "check", "clean@example.com",
		"--url", ts.URL,
		"--token", "test-token",
	})

	err := root.Execute()
	if err != nil {
		t.Fatalf("unexpected error for clean email: %v", err)
	}
}

func TestBlacklistCheckCmd_Blocked(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := client.BlacklistListResponse{
			Count: 1,
			Data: []client.BlacklistEntry{
				{
					ID:       1,
					Email:    "blocked@example.com",
					Blocked:  true,
					Reason:   "Unsubscribe",
					Inserted: "2026-10-12T10:00:00Z",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	root := NewRootCmd()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetErr(buf)

	root.SetArgs([]string{
		"blacklist", "check", "blocked@example.com",
		"--url", ts.URL,
		"--token", "test-token",
	})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for blocked email, got nil")
	}
	if !strings.Contains(err.Error(), "blacklisted") {
		t.Errorf("expected error message to contain 'blacklisted', got %v", err)
	}
}
