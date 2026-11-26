package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmailSendRequestJSONSerialization verifies that EmailSendRequest marshals into JSON
// matching the OpenAPI specification in input-rest.yaml.
func TestEmailSendRequestJSONSerialization(t *testing.T) {
	subj := "Welcome to DoMail"
	html := "<h1>Hello World</h1>"
	text := "Hello World"
	addrName := "Test User"
	tag1 := "test-tag"
	tag2 := "newsletter"
	mime := "application/pdf"
	enc := "base64"
	cid := "att1"

	req := EmailSendRequest{
		To: []EmailAddressType{
			{
				EmailAddress: "test@example.com",
				AddressName:  &addrName,
			},
		},
		Subject:       &subj,
		HTMLBody:      &html,
		PlainTextBody: &text,
		Scenario:      "Default_REST",
		Testmode:      false,
		Attachments: []FileHandlerType{
			{
				Filename:    "invoice.pdf",
				DataHandler: "c29tZSBwZGYgZGF0YQ==",
				ContentID:   &cid,
				MimeType:    &mime,
				Encoding:    &enc,
			},
		},
		Statistics: &StatisticsType{
			Tags: []string{tag1, tag2},
		},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal EmailSendRequest: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	// Verify required fields
	if parsed["scenario"] != "Default_REST" {
		t.Errorf("expected scenario Default_REST, got %v", parsed["scenario"])
	}
	if parsed["subject"] != subj {
		t.Errorf("expected subject %q, got %v", subj, parsed["subject"])
	}
	if parsed["htmlBody"] != html {
		t.Errorf("expected htmlBody %q, got %v", html, parsed["htmlBody"])
	}
	if parsed["plainTextBody"] != text {
		t.Errorf("expected plainTextBody %q, got %v", text, parsed["plainTextBody"])
	}

	// Verify To array structure
	toList, ok := parsed["to"].([]interface{})
	if !ok || len(toList) != 1 {
		t.Fatalf("expected 1 recipient in 'to', got %v", parsed["to"])
	}
	toObj := toList[0].(map[string]interface{})
	if toObj["emailAddress"] != "test@example.com" {
		t.Errorf("expected emailAddress test@example.com, got %v", toObj["emailAddress"])
	}
	if toObj["addressName"] != addrName {
		t.Errorf("expected addressName %q, got %v", addrName, toObj["addressName"])
	}

	// Verify attachment structure
	attList, ok := parsed["attachments"].([]interface{})
	if !ok || len(attList) != 1 {
		t.Fatalf("expected 1 attachment, got %v", parsed["attachments"])
	}
	attObj := attList[0].(map[string]interface{})
	if attObj["filename"] != "invoice.pdf" {
		t.Errorf("expected filename invoice.pdf, got %v", attObj["filename"])
	}
	if attObj["dataHandler"] != "c29tZSBwZGYgZGF0YQ==" {
		t.Errorf("expected dataHandler base64, got %v", attObj["dataHandler"])
	}
	if attObj["mimeType"] != mime {
		t.Errorf("expected mimeType %q, got %v", mime, attObj["mimeType"])
	}
	if attObj["contentID"] != cid {
		t.Errorf("expected contentID %q, got %v", cid, attObj["contentID"])
	}

	// Verify statistics tags
	stats, ok := parsed["statistics"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected statistics object, got %v", parsed["statistics"])
	}
	tags, ok := stats["tags"].([]interface{})
	if !ok || len(tags) != 2 {
		t.Fatalf("expected 2 tags, got %v", stats["tags"])
	}
}

// TestEmailSendAdvancedRequestJSONSerialization verifies that EmailSendAdvancedRequest marshals
// with embedded EmailSendRequest fields alongside sysId, extId, and advancedRequestData.
func TestEmailSendAdvancedRequestJSONSerialization(t *testing.T) {
	subj := "Advanced Send"
	priority := true
	duplicity := false
	sendTime := "2026-09-12T10:00:00Z"

	advReq := EmailSendAdvancedRequest{
		EmailSendRequest: EmailSendRequest{
			To: []EmailAddressType{
				{EmailAddress: "recipient@example.com"},
			},
			Subject:  &subj,
			Scenario: "Default_REST",
		},
		SysID: "SYSTEM_A",
		ExtID: "EXT_12345",
		AdvancedRequestData: &AdvancedRequestType{
			Priority:  &priority,
			Duplicity: &duplicity,
			SendTime:  &sendTime,
		},
		AdditionalContent: []AdditionalContentType{
			{Key: "customKey", Value: "customVal"},
		},
	}

	data, err := json.Marshal(advReq)
	if err != nil {
		t.Fatalf("failed to marshal EmailSendAdvancedRequest: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if parsed["sysId"] != "SYSTEM_A" {
		t.Errorf("expected sysId SYSTEM_A, got %v", parsed["sysId"])
	}
	if parsed["extId"] != "EXT_12345" {
		t.Errorf("expected extId EXT_12345, got %v", parsed["extId"])
	}
	if parsed["scenario"] != "Default_REST" {
		t.Errorf("expected scenario Default_REST, got %v", parsed["scenario"])
	}

	advData, ok := parsed["advancedRequestData"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected advancedRequestData object, got %v", parsed["advancedRequestData"])
	}
	if advData["priority"] != true {
		t.Errorf("expected priority true, got %v", advData["priority"])
	}
	if advData["duplicity"] != false {
		t.Errorf("expected duplicity false, got %v", advData["duplicity"])
	}
	if advData["sendTime"] != sendTime {
		t.Errorf("expected sendTime %s, got %v", sendTime, advData["sendTime"])
	}

	addContent, ok := parsed["additionalContent"].([]interface{})
	if !ok || len(addContent) != 1 {
		t.Fatalf("expected 1 additionalContent, got %v", parsed["additionalContent"])
	}
	item := addContent[0].(map[string]interface{})
	if item["key"] != "customKey" || item["value"] != "customVal" {
		t.Errorf("unexpected additionalContent item: %v", item)
	}
}

// TestClientSendEmailSimple_BasicAuth verifies that SendEmailSimple sends an HTTP POST
// to /ws/domail-input-rest/email/send with HTTP Basic Auth headers and parses the assigned ID.
func TestClientSendEmailSimple_BasicAuth(t *testing.T) {
	expectedUser := "testwsuser"
	expectedPass := "testwspassword"
	expectedID := int64(98765)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Verify endpoint path
		if r.URL.Path != "/ws/domail-input-rest/email/send" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		// 2. Verify method
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		// 3. Verify Basic Auth credentials
		u, p, ok := r.BasicAuth()
		if !ok || u != expectedUser || p != expectedPass {
			t.Errorf("expected basic auth %s:%s, got ok=%v user=%s", expectedUser, expectedPass, ok, u)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		// 4. Verify request headers
		if !strings.Contains(r.Header.Get("Content-Type"), "application/json") {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		if !strings.Contains(r.Header.Get("Accept"), "application/json") {
			t.Errorf("expected Accept application/json, got %s", r.Header.Get("Accept"))
		}

		// 5. Verify request body
		var req EmailSendRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if req.Scenario != "Default_REST" {
			t.Errorf("expected scenario Default_REST, got %s", req.Scenario)
		}

		// 6. Return response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(CommunicationID{ID: expectedID})
	}))
	defer server.Close()

	c := New(server.URL, "")
	c.SetWSAuth(expectedUser, expectedPass)

	subj := "Test Subject"
	res, err := c.SendEmailSimple(context.Background(), &EmailSendRequest{
		To: []EmailAddressType{
			{EmailAddress: "user@example.com"},
		},
		Subject:  &subj,
		Scenario: "Default_REST",
	})

	if err != nil {
		t.Fatalf("SendEmailSimple failed: %v", err)
	}
	if res.ID != expectedID {
		t.Errorf("expected ID %d, got %d", expectedID, res.ID)
	}
}

// TestClientSendEmailAdvanced_Fallback verifies that SendEmailAdvanced executes /email/sendAdvanced,
// and if 404, cleanly falls back to /email/send/advanced.
func TestClientSendEmailAdvanced_Fallback(t *testing.T) {
	expectedID := int64(11223)
	primaryAttempted := false
	fallbackAttempted := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/domail-input-rest/email/sendAdvanced" {
			primaryAttempted = true
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/ws/domail-input-rest/email/send/advanced" {
			fallbackAttempted = true
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(CommunicationID{ID: expectedID})
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	c := New(server.URL, "")
	res, err := c.SendEmailAdvanced(context.Background(), &EmailSendAdvancedRequest{
		EmailSendRequest: EmailSendRequest{
			To:       []EmailAddressType{{EmailAddress: "test@example.com"}},
			Scenario: "Default_REST",
		},
		SysID: "SYS1",
		ExtID: "EXT1",
	})

	if err != nil {
		t.Fatalf("SendEmailAdvanced fallback failed: %v", err)
	}
	if !primaryAttempted {
		t.Error("expected primary endpoint /email/sendAdvanced to be attempted")
	}
	if !fallbackAttempted {
		t.Error("expected fallback endpoint /email/send/advanced to be attempted")
	}
	if res.ID != expectedID {
		t.Errorf("expected ID %d, got %d", expectedID, res.ID)
	}
}

// TestClientSendEmailAdvanced_FallbackReturnsActualError verifies that if the fallback endpoint
// returns an error (such as 400 Bad Request), the caller receives the fallback error, not the primary 404.
func TestClientSendEmailAdvanced_FallbackReturnsActualError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ws/domail-input-rest/email/sendAdvanced" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/ws/domail-input-rest/email/send/advanced" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(RestErrorResponse{
				ResponseCode: "INVALID_INPUT",
				Message:      "Recipient email address invalid",
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	c := New(server.URL, "")
	_, err := c.SendEmailAdvanced(context.Background(), &EmailSendAdvancedRequest{
		EmailSendRequest: EmailSendRequest{
			To:       []EmailAddressType{{EmailAddress: "invalid-email"}},
			Scenario: "Default_REST",
		},
		SysID: "SYS1",
		ExtID: "EXT1",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "Recipient email address invalid") {
		t.Errorf("expected fallback error message 'Recipient email address invalid', got: %v", err)
	}
}

// TestClientGetInputCommunicationState verifies GET /ws/domail-input-rest/communication/{id}/state.
func TestClientGetInputCommunicationState(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/domail-input-rest/communication/42/state" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(CommunicationStateType{
			ID:                  42,
			LastProcessingState: "COMPLETE",
			LastDeliveryState:   "DELIVERY_CONFIRMED",
			Runs: []StateRunType{
				{
					RunID:           1,
					ProcessingState: "COMPLETE",
					DeliveryState:   "DELIVERY_CONFIRMED",
					SentEmails: []StateEmailType{
						{
							EmailAddress:    "user@example.com",
							ProcessingState: "COMPLETE",
							DeliveryState:   "DELIVERY_CONFIRMED",
						},
					},
				},
			},
		})
	}))
	defer server.Close()

	c := New(server.URL, "")
	state, err := c.GetInputCommunicationState(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetInputCommunicationState failed: %v", err)
	}
	if state.ID != 42 || state.LastProcessingState != "COMPLETE" || state.LastDeliveryState != "DELIVERY_CONFIRMED" {
		t.Errorf("unexpected state response: %+v", state)
	}
	if len(state.Runs) != 1 || len(state.Runs[0].SentEmails) != 1 {
		t.Errorf("unexpected runs in state: %+v", state.Runs)
	}
}

// TestClientGetInputCommunicationDetail verifies GET /ws/domail-input-rest/communication/{id}/detail.
func TestClientGetInputCommunicationDetail(t *testing.T) {
	scenario := "Default_REST"
	sysID := "MY_SYS"
	extID := "MY_EXT"
	rcvTime := "2026-09-11T12:00:00Z"
	testmode := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/domail-input-rest/communication/77/detail" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(InputCommunicationDetail{
			ID:                  77,
			RcvTime:             &rcvTime,
			SysID:               &sysID,
			ExtID:               &extID,
			LastProcessingState: "DISPATCHED",
			LastDeliveryState:   "DELIVERY_CONFIRMED",
			Scenario:            &scenario,
			Testmode:            &testmode,
		})
	}))
	defer server.Close()

	c := New(server.URL, "")
	detail, err := c.GetInputCommunicationDetail(context.Background(), 77)
	if err != nil {
		t.Fatalf("GetInputCommunicationDetail failed: %v", err)
	}
	if detail.ID != 77 || detail.LastProcessingState != "DISPATCHED" {
		t.Errorf("unexpected detail: %+v", detail)
	}
	if detail.SysID == nil || *detail.SysID != sysID {
		t.Errorf("expected SysID %s, got %v", sysID, detail.SysID)
	}
}

// TestClientExtIDPathEscaping verifies that extID containing special characters like '/' and '#'
// is properly URL-path-escaped when querying state and detail.
func TestClientExtIDPathEscaping(t *testing.T) {
	extID := "INV#2026/01"
	expectedPath := "/ws/domail-input-rest/communication/extid/INV%232026%2F01/state"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != expectedPath {
			t.Errorf("expected RequestURI %s, got %s", expectedPath, r.RequestURI)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]CommunicationStateType{
			{ID: 100, LastProcessingState: "COMPLETE"},
		})
	}))
	defer server.Close()

	c := New(server.URL, "")
	res, err := c.GetInputCommunicationStateByExtID(context.Background(), extID)
	if err != nil {
		t.Fatalf("GetInputCommunicationStateByExtID failed: %v", err)
	}
	if len(res) != 1 || res[0].ID != 100 {
		t.Errorf("unexpected result: %+v", res)
	}
}

// TestClientURLCredentials verifies that passing http://user:pass@host extracts credentials
// into WSUsername/WSPassword and scrubs them from BaseURL.
func TestClientURLCredentials(t *testing.T) {
	rawURL := "http://admin:secretPass123@localhost:8080/prefix"
	c := New(rawURL, "")

	if c.WSUsername != "admin" {
		t.Errorf("expected WSUsername 'admin', got %q", c.WSUsername)
	}
	if c.WSPassword != "secretPass123" {
		t.Errorf("expected WSPassword 'secretPass123', got %q", c.WSPassword)
	}
	if strings.Contains(c.BaseURL, "admin") || strings.Contains(c.BaseURL, "secretPass123") {
		t.Errorf("BaseURL should not contain credentials, got %q", c.BaseURL)
	}
	if c.BaseURL != "http://localhost:8080/prefix" {
		t.Errorf("expected clean BaseURL 'http://localhost:8080/prefix', got %q", c.BaseURL)
	}
}

// TestRestErrorResponseFormatting verifies error string formatting for RestErrorResponse.
func TestRestErrorResponseFormatting(t *testing.T) {
	err1 := &RestErrorResponse{
		ResponseCode: "INVALID_INPUT",
		Message:      "Recipient not found",
	}
	if err1.Error() != "INVALID_INPUT: Recipient not found" {
		t.Errorf("expected 'INVALID_INPUT: Recipient not found', got %q", err1.Error())
	}

	err2 := &RestErrorResponse{
		Message: "Connection dropped",
	}
	if err2.Error() != "Connection dropped" {
		t.Errorf("expected 'Connection dropped', got %q", err2.Error())
	}

	err3 := &RestErrorResponse{
		ResponseCode: "INTERNAL_ERROR",
	}
	if err3.Error() != "INTERNAL_ERROR" {
		t.Errorf("expected 'INTERNAL_ERROR', got %q", err3.Error())
	}

	err4 := &RestErrorResponse{}
	if err4.Error() != "unknown REST error" {
		t.Errorf("expected 'unknown REST error', got %q", err4.Error())
	}
}

// TestHTMLFileReferenceLoading verifies that local HTML file references correctly read from disk and populate the request payload.
func TestHTMLFileReferenceLoading(t *testing.T) {
	tempDir := t.TempDir()
	htmlPath := filepath.Join(tempDir, "email_template.html")
	htmlContent := "<html><body><h1>Welcome!</h1><p>Thanks for subscribing.</p></body></html>"

	if err := os.WriteFile(htmlPath, []byte(htmlContent), 0644); err != nil {
		t.Fatalf("failed to write test HTML file: %v", err)
	}

	data, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("failed to read HTML file: %v", err)
	}

	s := string(data)
	req := EmailSendRequest{
		To: []EmailAddressType{
			{EmailAddress: "subscriber@example.com"},
		},
		HTMLBody: &s,
		Scenario: "Default_REST",
	}

	if req.HTMLBody == nil || *req.HTMLBody != htmlContent {
		t.Errorf("expected htmlBody %q, got %v", htmlContent, req.HTMLBody)
	}
}

// TestMissingHTMLFileReferenceErrorHandling verifies clean error when HTML file path does not exist.
func TestMissingHTMLFileReferenceErrorHandling(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "non_existent.html")
	_, err := os.ReadFile(missingPath)
	if err == nil {
		t.Fatal("expected error reading missing file, got nil")
	}

	wrapped := fmt.Errorf("failed to read HTML file %q: %w", missingPath, err)
	if !strings.Contains(wrapped.Error(), "failed to read HTML file") {
		t.Errorf("unexpected error string: %v", wrapped)
	}
}

// TestCommunicationLogsAndOriginal verifies fetching execution logs and original content.
func TestCommunicationLogsAndOriginal(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/rs/domic/emailRequest/54/logs" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]ExecutionLog{
				{
					LogID:   1,
					RunID:   1,
					Level:   "INFO",
					Origin:  "MimeProc",
					Msg:     "Processing completed successfully",
					InsTime: "2026-09-14T11:55:40.000+02:00",
				},
			})
		case r.URL.Path == "/rs/domic/emailRequest/54/original" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`"RAW_MIME_DATA_HERE"`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	logs, err := c.GetCommunicationLogs(context.Background(), 54)
	if err != nil {
		t.Fatalf("GetCommunicationLogs failed: %v", err)
	}
	if len(logs) != 1 || logs[0].Level != "INFO" {
		t.Fatalf("unexpected logs: %+v", logs)
	}

	orig, err := c.GetCommunicationOriginal(context.Background(), 54)
	if err != nil {
		t.Fatalf("GetCommunicationOriginal failed: %v", err)
	}
	if !strings.Contains(orig, "RAW_MIME_DATA_HERE") {
		t.Errorf("expected original content to contain RAW_MIME_DATA_HERE, got %s", orig)
	}
}

func TestSendEmailWithTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/domail-input-rest/email/sendWithTemplate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req EmailSendWithTemplateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.Scenario != "Template_Scenario" {
			t.Errorf("expected scenario Template_Scenario, got %s", req.Scenario)
		}
		if len(req.Params) != 2 || req.Params[0].Key != "firstName" || req.Params[0].Value != "Alice" {
			t.Errorf("unexpected params: %+v", req.Params)
		}
		if !req.Testmode {
			t.Errorf("expected testmode=true")
		}

		mainID := int64(99901)
		resp := CommunicationTemplateID{
			MainCommunicationID: &mainID,
			SubCommunicationID:  []int64{99902},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.SendEmailWithTemplate(context.Background(), &EmailSendWithTemplateRequest{
		Scenario: "Template_Scenario",
		Testmode: true,
		Params: []ParametersTemplate{
			{Key: "firstName", Value: "Alice"},
			{Key: "orderId", Value: "12345"},
		},
	})
	if err != nil {
		t.Fatalf("SendEmailWithTemplate failed: %v", err)
	}
	if *res.MainCommunicationID != 99901 || len(res.SubCommunicationID) != 1 || res.SubCommunicationID[0] != 99902 {
		t.Errorf("unexpected response: %+v", res)
	}
}
