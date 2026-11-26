package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/domail-io/domail-cli/internal/client"
)

func TestScriptCreateWithFile(t *testing.T) {
	var receivedScript client.NewScript

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/script" && r.Method == http.MethodPut {
			if err := json.NewDecoder(r.Body).Decode(&receivedScript); err != nil {
				t.Errorf("failed to decode script: %v", err)
			}
			resp := client.Script{
				ID:          555,
				Name:        receivedScript.Name,
				Description: receivedScript.Description,
				Script:      receivedScript.Script,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	scriptPath := filepath.Join(tempDir, "sample.js")
	fileCode := "// Sample javascript script\nto();\nfrom();\nreturnPath();"
	if err := os.WriteFile(scriptPath, []byte(fileCode), 0644); err != nil {
		t.Fatalf("failed to write temp script file: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"script", "create",
		"--name", "TestFromFile",
		"--file", scriptPath,
		"--description", "Created from local file",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("command execution failed: %v", err)
	}

	if receivedScript.Name != "TestFromFile" {
		t.Errorf("expected script name TestFromFile, got %s", receivedScript.Name)
	}
	if receivedScript.Script != fileCode {
		t.Errorf("expected script code %q, got %q", fileCode, receivedScript.Script)
	}
	if receivedScript.Description != "Created from local file" {
		t.Errorf("expected description 'Created from local file', got %s", receivedScript.Description)
	}
}

func TestScriptUpdateWithFile(t *testing.T) {
	var receivedScript client.NewScript

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/script/555" {
			if r.Method == http.MethodGet {
				existing := client.Script{
					ID:          555,
					Name:        "ExistingScript",
					Description: "Existing description",
					Script:      "initial code",
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(existing)
				return
			}
			if r.Method == http.MethodPost {
				if err := json.NewDecoder(r.Body).Decode(&receivedScript); err != nil {
					t.Errorf("failed to decode script: %v", err)
				}
				resp := client.Script{
					ID:          555,
					Name:        receivedScript.Name,
					Description: receivedScript.Description,
					Script:      receivedScript.Script,
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(resp)
				return
			}
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	scriptPath := filepath.Join(tempDir, "updated.js")
	updatedCode := "// Updated javascript code\nhtml();"
	if err := os.WriteFile(scriptPath, []byte(updatedCode), 0644); err != nil {
		t.Fatalf("failed to write temp script file: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"script", "update", "555",
		"--file", scriptPath,
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("command execution failed: %v", err)
	}

	if receivedScript.Name != "ExistingScript" {
		t.Errorf("expected preserved name ExistingScript, got %s", receivedScript.Name)
	}
	if receivedScript.Script != updatedCode {
		t.Errorf("expected updated script code %q, got %q", updatedCode, receivedScript.Script)
	}
}
