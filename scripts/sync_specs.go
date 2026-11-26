// Package main provides a utility to synchronize OpenAPI specifications from a live DoMail
// tenant into the spec/ directory.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	urlFlag    = flag.String("url", os.Getenv("DOMAIL_URL"), "Base URL of the running DoMail instance (e.g. https://<tenant>.cloud.domail.io)")
	tenantFlag = flag.String("tenant", os.Getenv("DOMAIL_TENANT"), "Tenant name (e.g. example)")
	targetDir  = flag.String("target", "spec", "Target directory where specs should be written")
)

func main() {
	flag.Parse()

	// 1. Resolve base URL
	baseURL := strings.TrimRight(*urlFlag, "/")
	if baseURL == "" && *tenantFlag != "" {
		baseURL = fmt.Sprintf("https://%s.cloud.domail.io", strings.TrimSpace(*tenantFlag))
	}

	if baseURL == "" {
		fmt.Fprintln(os.Stderr, "Error: tenant or base URL must be specified to sync specs (e.g., -tenant example or -url https://<tenant>.cloud.domail.io)")
		os.Exit(1)
	}

	if err := os.MkdirAll(*targetDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating target directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Fetching published specifications from: %s\n", baseURL)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 2. Fetch Management API (/rs/v2/api-docs)
	mgmURL := fmt.Sprintf("%s/rs/v2/api-docs", baseURL)
	mgmFile := filepath.Join(*targetDir, "management.json")
	if err := downloadJSON(client, mgmURL, mgmFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching management API specification: %v\n", err)
		os.Exit(1)
	}

	// 3. Fetch Ingestion API (/ws/domail-input-rest/v3/api-docs or /ws/v2/api-docs)
	ingURL := fmt.Sprintf("%s/ws/domail-input-rest/v3/api-docs", baseURL)
	ingFile := filepath.Join(*targetDir, "ingestion.json")
	if err := downloadJSON(client, ingURL, ingFile); err != nil {
		ingURL2 := fmt.Sprintf("%s/ws/v2/api-docs", baseURL)
		if err2 := downloadJSON(client, ingURL2, ingFile); err2 != nil {
			fmt.Printf("Note: Ingestion API spec not fetched (%v)\n", err)
		}
	}

	fmt.Println("Specifications successfully synced from published instance.")
}

func downloadJSON(client *http.Client, url, dst string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected HTTP status %s from %s", resp.Status, url)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	// Format pretty JSON if valid
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "  "); err == nil {
		body = prettyJSON.Bytes()
	}

	if err := os.WriteFile(dst, body, 0644); err != nil {
		return err
	}

	fmt.Printf("Saved %s -> %s (%d bytes)\n", url, dst, len(body))
	return nil
}
