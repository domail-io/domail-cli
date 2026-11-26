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

func TestTemplateListCmd(t *testing.T) {
	var receivedReq client.TemplateListRequest

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/templateListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		if err := json.NewDecoder(r.Body).Decode(&receivedReq); err != nil {
			t.Fatalf("failed to decode TemplateListRequest: %v", err)
		}

		// Ensure filter is not null (backend Spring controller requirement)
		if receivedReq.Filter == nil {
			t.Errorf("expected non-null Filter in request")
		}

		resp := client.TemplateListResponse{
			Count: 1,
			Data: []client.TemplateEntry{
				{
					ID:          101,
					Name:        "OrderConfirmation",
					Description: "Transactional confirmation template",
					Created:     "2026-01-01 10:00:00",
					Changed:     "2026-01-02 11:00:00",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "list",
		"--name", "OrderConfirmation",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template list failed: %v", err)
	}

	if receivedReq.Filter == nil || receivedReq.Filter.Name != "OrderConfirmation" {
		t.Errorf("expected filter name OrderConfirmation, got %+v", receivedReq.Filter)
	}

	output := buf.String()
	if !strings.Contains(output, "OrderConfirmation") || !strings.Contains(output, "101") {
		t.Errorf("expected output to contain template details, got %q", output)
	}
}

func TestTemplateGetCmd(t *testing.T) {
	id := int64(101)
	ver := int32(2)
	templateHTML := "<html><body><h1>Hello ${name}</h1></body></html>"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template/101" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		resp := client.TemplateDetailInformation{
			ID:          &id,
			Version:     &ver,
			Name:        "TestTemplate",
			Description: "Sample template description",
			BodyHTML:    templateHTML,
			EmailParams: &client.EmailParams{
				Subject:     "Welcome to service",
				AddressName: "Support Team",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	outFile := filepath.Join(tempDir, "rendered.html")

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "get", "101",
		"--out", outFile,
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template get failed: %v", err)
	}

	savedContent, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}
	if string(savedContent) != templateHTML {
		t.Errorf("expected saved content %q, got %q", templateHTML, string(savedContent))
	}
}

func TestTemplateValidateCmd(t *testing.T) {
	id := int64(101)
	ver := int32(1)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/template/101" && r.Method == http.MethodGet {
			resp := client.TemplateDetailInformation{
				ID:       &id,
				Version:  &ver,
				Name:     "ExistingTemplate",
				BodyHTML: "<p>${valid_var}</p>",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		if r.URL.Path == "/rs/domic/template/101/validate" && r.Method == http.MethodPost {
			var update client.TemplateDetailUpdate
			if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
				t.Fatalf("failed to decode validate body: %v", err)
			}

			var valResp client.ValidationResponse
			if strings.Contains(update.BodyHTML, "syntax_error") {
				valResp = client.ValidationResponse{
					Valid:   false,
					Message: "Syntax error on line 1, column 5 in template",
				}
			} else {
				valResp = client.ValidationResponse{
					Valid:   true,
					Message: "Template is valid",
				}
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(valResp)
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	// 1. Test valid template
	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "validate", "101",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("expected validation to pass, got: %v", err)
	}
	if !strings.Contains(buf.String(), "is valid") {
		t.Errorf("expected 'is valid' in output, got %q", buf.String())
	}

	// 2. Test invalid template syntax with inline HTML
	ResetFlags()
	rootCmd2 := NewRootCmd()
	buf2 := new(bytes.Buffer)
	rootCmd2.SetOut(buf2)
	rootCmd2.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "validate", "101",
		"--html", "<#syntax_error>",
	})

	if err := rootCmd2.ExecuteContext(context.Background()); err == nil {
		t.Fatalf("expected validation error for invalid syntax, but got success")
	}
}

func TestTemplateCreateCmd(t *testing.T) {
	var receivedNew client.NewTemplateDetail
	var receivedUpdate client.TemplateDetailUpdate
	var updateCalled bool

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/template" && r.Method == http.MethodPut {
			if err := json.NewDecoder(r.Body).Decode(&receivedNew); err != nil {
				t.Fatalf("failed to decode NewTemplateDetail: %v", err)
			}
			newID := int64(202)
			ver := int32(1)
			resp := client.TemplateDetailInformation{
				ID:          &newID,
				Version:     &ver,
				Name:        receivedNew.Name,
				Description: receivedNew.Description,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		if r.URL.Path == "/rs/domic/template/202" && r.Method == http.MethodPost {
			updateCalled = true
			if err := json.NewDecoder(r.Body).Decode(&receivedUpdate); err != nil {
				t.Fatalf("failed to decode TemplateDetailUpdate: %v", err)
			}
			newID := int64(202)
			ver := int32(1)
			resp := client.TemplateDetailInformation{
				ID:          &newID,
				Version:     &ver,
				Name:        receivedUpdate.Name,
				Description: receivedUpdate.Description,
				BodyHTML:    receivedUpdate.BodyHTML,
				EmailParams: receivedUpdate.EmailParams,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	tmplPath := filepath.Join(tempDir, "body.html")
	htmlMarkup := "<h1>Welcome to DoMail</h1>"
	if err := os.WriteFile(tmplPath, []byte(htmlMarkup), 0644); err != nil {
		t.Fatalf("failed to write test HTML: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "create",
		"--name", "WelcomeEmail",
		"--description", "New customer onboarding",
		"--file", tmplPath,
		"--subject", "Welcome Onboard",
		"--address-name", "Onboarding Team",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template create failed: %v", err)
	}

	if receivedNew.Name != "WelcomeEmail" {
		t.Errorf("expected initial template name WelcomeEmail, got %s", receivedNew.Name)
	}
	if !updateCalled {
		t.Errorf("expected update to be called with file HTML and subject")
	}
	if receivedUpdate.BodyHTML != htmlMarkup {
		t.Errorf("expected bodyHtml %q, got %q", htmlMarkup, receivedUpdate.BodyHTML)
	}
	if receivedUpdate.EmailParams == nil || receivedUpdate.EmailParams.Subject != "Welcome Onboard" {
		t.Errorf("expected subject 'Welcome Onboard', got %+v", receivedUpdate.EmailParams)
	}
}

func TestTemplateUpdateCmd(t *testing.T) {
	id := int64(303)
	ver := int32(1)
	var receivedUpdate client.TemplateDetailUpdate

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/template/303" && r.Method == http.MethodGet {
			resp := client.TemplateDetailInformation{
				ID:          &id,
				Version:     &ver,
				Name:        "OldName",
				Description: "Old Description",
				BodyHTML:    "<p>Old body</p>",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		if r.URL.Path == "/rs/domic/template/303" && r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&receivedUpdate); err != nil {
				t.Fatalf("failed to decode TemplateDetailUpdate: %v", err)
			}
			resp := client.TemplateDetailInformation{
				ID:          &id,
				Version:     &ver,
				Name:        receivedUpdate.Name,
				Description: receivedUpdate.Description,
				BodyHTML:    receivedUpdate.BodyHTML,
				EmailParams: receivedUpdate.EmailParams,
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "update", "303",
		"--name", "UpdatedName",
		"--html", "<p>New body content</p>",
		"--subject", "Updated Subject",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template update failed: %v", err)
	}

	if receivedUpdate.Name != "UpdatedName" {
		t.Errorf("expected updated name UpdatedName, got %s", receivedUpdate.Name)
	}
	if receivedUpdate.BodyHTML != "<p>New body content</p>" {
		t.Errorf("expected bodyHtml '<p>New body content</p>', got %s", receivedUpdate.BodyHTML)
	}
	if receivedUpdate.EmailParams == nil || receivedUpdate.EmailParams.Subject != "Updated Subject" {
		t.Errorf("expected subject 'Updated Subject', got %+v", receivedUpdate.EmailParams)
	}
}

func TestTemplateCreateCmd_WithSampleAndGenSampleData(t *testing.T) {
	var receivedNew client.NewTemplateDetail
	var receivedUpdate client.TemplateDetailUpdate
	var uploadCalled bool
	var analyzeCalled bool

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/rs/domic/template" && r.Method == http.MethodPut {
			_ = json.NewDecoder(r.Body).Decode(&receivedNew)
			newID := int64(501)
			ver := int32(1)
			resp := client.TemplateDetailInformation{
				ID:          &newID,
				Version:     &ver,
				Name:        receivedNew.Name,
				Description: receivedNew.Description,
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		if r.URL.Path == "/rs/domic/templateFile/501" && r.Method == http.MethodPost {
			uploadCalled = true
			var req client.TemplateFileRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(client.TemplateFileResponse{
				URI: "primary_sample.csv",
			})
			return
		}

		if strings.HasPrefix(r.URL.Path, "/rs/domic/templateFile/501/") && strings.HasSuffix(r.URL.Path, "/analyze") && r.Method == http.MethodPost {
			analyzeCalled = true
			_ = json.NewEncoder(w).Encode(client.TemplateFileAnalyzeResponse{
				Columns: []client.TemplateColumn{
					{ColumnOrder: 1, OriginalColumnName: "user_name"},
					{ColumnOrder: 2, OriginalColumnName: "order_id"},
					{ColumnOrder: 3, OriginalColumnName: "amount"},
				},
			})
			return
		}

		if r.URL.Path == "/rs/domic/template/501" && r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&receivedUpdate)
			newID := int64(501)
			ver := int32(1)
			_ = json.NewEncoder(w).Encode(client.TemplateDetailInformation{
				ID:       &newID,
				Version:  &ver,
				Name:     receivedUpdate.Name,
				BodyHTML: receivedUpdate.BodyHTML,
				Source:   receivedUpdate.Source,
			})
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	tmplPath := filepath.Join(tempDir, "order.html")
	samplePath := filepath.Join(tempDir, "order_sample.csv")

	htmlMarkup := "<h1>Order confirmation for ${user_name}</h1><p>Order: ${order_id}</p><p>Total: ${amount}</p>"
	if err := os.WriteFile(tmplPath, []byte(htmlMarkup), 0644); err != nil {
		t.Fatalf("failed to write test HTML: %v", err)
	}

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "create",
		"--name", "OrderTemplate",
		"--template", tmplPath,
		"--sample", samplePath,
		"--gen-sample-data",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template create with gen-sample-data failed: %v", err)
	}

	// 1. Verify that sample file was actually created on disk
	sampleData, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatalf("expected sample file to be generated at %q: %v", samplePath, err)
	}
	contentStr := string(sampleData)
	if !strings.Contains(contentStr, `"user_name"`) || !strings.Contains(contentStr, `"order_id"`) || !strings.Contains(contentStr, `"amount"`) {
		t.Errorf("sample file does not contain expected quoted headers: %s", contentStr)
	}

	// 2. Verify backend interactions
	if !uploadCalled {
		t.Errorf("expected UploadTemplateFile to be called")
	}
	if !analyzeCalled {
		t.Errorf("expected AnalyzeTemplateFile to be called")
	}
	if receivedUpdate.Source == nil {
		t.Fatalf("expected template update to have Source populated")
	}
	if receivedUpdate.Source.URI != "primary_sample.csv" {
		t.Errorf("expected Source.URI 'primary_sample.csv', got %s", receivedUpdate.Source.URI)
	}
	if len(receivedUpdate.Source.Columns) != 3 {
		t.Errorf("expected 3 columns in source contract, got %d", len(receivedUpdate.Source.Columns))
	}
}

func TestTemplateCreateCmd_WithAdditionalSample(t *testing.T) {
	var receivedUpdate client.TemplateDetailUpdate

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/rs/domic/template" && r.Method == http.MethodPut {
			newID := int64(601)
			ver := int32(1)
			_ = json.NewEncoder(w).Encode(client.TemplateDetailInformation{
				ID:      &newID,
				Version: &ver,
				Name:    "InvoiceTmpl",
			})
			return
		}

		if r.URL.Path == "/rs/domic/templateFile/601" && r.Method == http.MethodPost {
			var req client.TemplateFileRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			_ = json.NewEncoder(w).Encode(client.TemplateFileResponse{
				URI: req.Name,
			})
			return
		}

		if strings.HasPrefix(r.URL.Path, "/rs/domic/templateFile/601/") && strings.HasSuffix(r.URL.Path, "/analyze") && r.Method == http.MethodPost {
			_ = json.NewEncoder(w).Encode(client.TemplateFileAnalyzeResponse{
				Columns: []client.TemplateColumn{
					{ColumnOrder: 1, OriginalColumnName: "id"},
				},
			})
			return
		}

		if r.URL.Path == "/rs/domic/template/601" && r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&receivedUpdate)
			newID := int64(601)
			ver := int32(1)
			_ = json.NewEncoder(w).Encode(client.TemplateDetailInformation{
				ID:       &newID,
				Version:  &ver,
				Name:     receivedUpdate.Name,
				BodyHTML: receivedUpdate.BodyHTML,
			})
			return
		}

		http.NotFound(w, r)
	}))
	defer ts.Close()

	tempDir := t.TempDir()
	tmplPath := filepath.Join(tempDir, "invoice.html")
	primarySample := filepath.Join(tempDir, "invoice.csv")
	itemsSample := filepath.Join(tempDir, "items.csv")

	_ = os.WriteFile(tmplPath, []byte("<p>Invoice: ${inv_id}</p>"), 0644)
	_ = os.WriteFile(primarySample, []byte(`"inv_id","customer"`+"\r\n"+`"INV-1","Acme"`), 0644)
	_ = os.WriteFile(itemsSample, []byte(`"item_id","inv_id","desc"`+"\r\n"+`"1","INV-1","Widget"`), 0644)

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "create",
		"--name", "InvoiceTmpl",
		"--template", tmplPath,
		"--sample", primarySample,
		"--additional-sample", itemsSample + ":inv_id:inv_id",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template create with additional sample failed: %v", err)
	}

	if len(receivedUpdate.AdditionalTables) != 1 {
		t.Fatalf("expected 1 additional table, got %d", len(receivedUpdate.AdditionalTables))
	}
	table := receivedUpdate.AdditionalTables[0]
	if table.JoinColumnPrimary != "inv_id" || table.JoinColumnTable != "inv_id" {
		t.Errorf("unexpected join keys: primary=%s, table=%s", table.JoinColumnPrimary, table.JoinColumnTable)
	}
}

func TestTemplateDeleteCmd(t *testing.T) {
	var deleteCalled bool

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/template/701" && r.Method == http.MethodDelete {
			deleteCalled = true
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	ResetFlags()
	rootCmd := NewRootCmd()
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{
		"--url", ts.URL,
		"--token", "test-token",
		"template", "delete", "701",
		"-y",
	})

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("template delete failed: %v", err)
	}

	if !deleteCalled {
		t.Errorf("expected DeleteTemplate endpoint to be called")
	}
}
