package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/domail-io/domail-cli/internal/client"
)

func TestCommPreviewCmd(t *testing.T) {
	previewResp := client.PreviewInfo{
		Subject:   "Weekly Digest",
		HTMLText:  "<h1>Weekly Digest</h1><p>Here are your updates.</p>",
		PlainText: "Weekly Digest\nHere are your updates.",
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/emailRequest/5001/preview/1" && r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(previewResp)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	outFile := filepath.Join(tempDir, "preview.html")

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"comm", "preview", "5001",
		"--out", outFile,
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("comm preview failed: %v", err)
	}

	saved, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read saved preview file: %v", err)
	}
	if string(saved) != previewResp.HTMLText {
		t.Errorf("expected preview %q, got %q", previewResp.HTMLText, string(saved))
	}
}

func TestCommSendTemplateAdvancedCmd_JSON(t *testing.T) {
	var receivedReq client.EmailSendWithTemplateAdvancedRequest

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/domail-input-rest/email/sendWithTemplateAdvanced" && r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&receivedReq); err != nil {
				t.Fatalf("failed to decode advanced request: %v", err)
			}
			mainID := int64(9001)
			subIDs := []int64{9002, 9003}
			resp := client.CommunicationTemplateID{
				MainCommunicationID: &mainID,
				SubCommunicationID:  subIDs,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	jsonDatasetPath := filepath.Join(tempDir, "dataset.json")
	jsonContent := `[
		{"name": "Alice", "email": "alice@example.com", "due": "$50"},
		{"name": "Bob", "email": "bob@example.com", "due": "$75"}
	]`
	if err := os.WriteFile(jsonDatasetPath, []byte(jsonContent), 0644); err != nil {
		t.Fatalf("failed to write json dataset: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"comm", "send-template-advanced",
		"--scenario", "InvoiceCampaign",
		"--sys-id", "CRM-SYS",
		"--ext-id", "BATCH-2026-09",
		"--data-file", jsonDatasetPath,
		"--testmode",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("send-template-advanced failed: %v", err)
	}

	if receivedReq.Scenario != "InvoiceCampaign" {
		t.Errorf("expected scenario InvoiceCampaign, got %s", receivedReq.Scenario)
	}
	if receivedReq.SysID != "CRM-SYS" || receivedReq.ExtID != "BATCH-2026-09" {
		t.Errorf("unexpected sysId/extId: %s / %s", receivedReq.SysID, receivedReq.ExtID)
	}
	if !receivedReq.Testmode {
		t.Errorf("expected testmode true")
	}
	if len(receivedReq.TemplateDataJSON) != 2 {
		t.Fatalf("expected 2 JSON items, got %d", len(receivedReq.TemplateDataJSON))
	}
	if receivedReq.TemplateDataJSON[0]["name"] != "Alice" {
		t.Errorf("expected first recipient Alice, got %v", receivedReq.TemplateDataJSON[0]["name"])
	}

	output := buf.String()
	if !strings.Contains(output, "9001") || !strings.Contains(output, "9002,9003") {
		t.Errorf("expected main and sub communication IDs in output, got %q", output)
	}
}

func TestCommSendTemplateCmd_WithDataFile(t *testing.T) {
	var receivedReq client.EmailSendWithTemplateAdvancedRequest

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/domail-input-rest/email/sendWithTemplateAdvanced" && r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&receivedReq); err != nil {
				t.Fatalf("failed to decode advanced request: %v", err)
			}
			mainID := int64(8888)
			resp := client.CommunicationTemplateID{
				MainCommunicationID: &mainID,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	csvDatasetPath := filepath.Join(tempDir, "dataset.csv")
	csvContent := "email,name,discount\nalice@example.com,Alice,10%\nbob@example.com,Bob,20%"
	if err := os.WriteFile(csvDatasetPath, []byte(csvContent), 0644); err != nil {
		t.Fatalf("failed to write csv dataset: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"comm", "send-template",
		"--scenario", "PromoCampaign",
		"--sys-id", "ERP-SYS",
		"--ext-id", "PROMO-CSV-1",
		"--data-file", csvDatasetPath,
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("send-template with --data-file failed: %v", err)
	}

	if receivedReq.Scenario != "PromoCampaign" {
		t.Errorf("expected scenario PromoCampaign, got %s", receivedReq.Scenario)
	}
	if len(receivedReq.TemplateDataCSV) != 1 {
		t.Fatalf("expected 1 CSV attachment in TemplateDataCSV, got %d", len(receivedReq.TemplateDataCSV))
	}
	if receivedReq.TemplateDataCSV[0].Filename != "dataset.csv" {
		t.Errorf("expected filename dataset.csv, got %s", receivedReq.TemplateDataCSV[0].Filename)
	}
}
