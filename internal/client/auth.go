package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Login authenticates against /rs/login and returns the JWT token
func (c *Client) Login(ctx context.Context, username, password string) (string, error) {
	loginReq := LoginRequest{
		Username: username,
		Password: password,
	}

	bodyBytes, err := json.Marshal(loginReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal login request: %w", err)
	}

	url := c.Path("login")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create login request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read login response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if jsonErr := json.Unmarshal(respBytes, &apiErr); jsonErr == nil && apiErr.Status != 0 {
			return "", &apiErr
		}
		return "", fmt.Errorf("login failed with HTTP %d: %s", resp.StatusCode, string(respBytes))
	}

	authHeader := resp.Header.Get("Authorization")
	if authHeader == "" {
		// Fallback check case-insensitive headers
		for k, v := range resp.Header {
			if strings.EqualFold(k, "authorization") && len(v) > 0 {
				authHeader = v[0]
				break
			}
		}
	}

	if authHeader == "" {
		return "", fmt.Errorf("login succeeded but no Authorization header was returned by server")
	}

	token := strings.TrimSpace(authHeader)
	if strings.HasPrefix(strings.ToLower(token), "bearer ") {
		token = strings.TrimSpace(token[7:])
	}

	c.Token = token
	return token, nil
}
