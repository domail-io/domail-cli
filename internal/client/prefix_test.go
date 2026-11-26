package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/domail-io/domail-cli/internal/client"
)

func TestAPIPrefix_AutoDetectionAndRouting(t *testing.T) {
	// 1. Cloud URL defaults to "rs"
	cCloud := client.New("https://example.cloud.domail.io", "")
	if cCloud.GetAPIPrefix() != "rs" {
		t.Fatalf("expected prefix 'rs', got '%s'", cCloud.GetAPIPrefix())
	}
	if path := cCloud.Path("login"); path != "https://example.cloud.domail.io/rs/login" {
		t.Fatalf("unexpected path: %s", path)
	}
	if domicPath := cCloud.DomicPath("scenarioListRequest"); domicPath != "https://example.cloud.domail.io/rs/domic/scenarioListRequest" {
		t.Fatalf("unexpected domicPath: %s", domicPath)
	}

	// 2. Containerized URL with port 18080 and 8-char hex auto-detects "dr"
	cCluster := client.New("http://cluster.internal:18080/0b7f5ac7", "")
	if cCluster.GetAPIPrefix() != "dr" {
		t.Fatalf("expected prefix 'dr', got '%s'", cCluster.GetAPIPrefix())
	}
	if path := cCluster.Path("login"); path != "http://cluster.internal:18080/0b7f5ac7/dr/login" {
		t.Fatalf("unexpected path: %s", path)
	}
	if domicPath := cCluster.DomicPath("scenarioListRequest"); domicPath != "http://cluster.internal:18080/0b7f5ac7/dr/domic/scenarioListRequest" {
		t.Fatalf("unexpected domicPath: %s", domicPath)
	}

	// 3. Test HTTP request rewrite in c.Do
	var receivedURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedURL = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"OK"}`))
	}))
	defer ts.Close()

	cTest := client.New(ts.URL, "")
	cTest.SetAPIPrefix("dr")

	// Call with standard /rs/ path, should be rewritten to /dr/
	_, err := cTest.Do(context.Background(), http.MethodGet, "/rs/domic/isAlive", nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if receivedURL != "/dr/domic/isAlive" {
		t.Fatalf("expected rewritten URL '/dr/domic/isAlive', got '%s'", receivedURL)
	}
}
