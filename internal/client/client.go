package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultTimeout = 30 * time.Second
)

// Client handles communication with Domail REST API
type Client struct {
	BaseURL    string
	APIPrefix  string
	Token      string
	WSUsername string
	WSPassword string
	HTTPClient *http.Client
}

// New creates a new Domail API client
func New(baseURL string, token string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")

	var wsUser, wsPass string
	if u, err := url.Parse(baseURL); err == nil && u.User != nil {
		wsUser = u.User.Username()
		wsPass, _ = u.User.Password()
		u.User = nil
		baseURL = strings.TrimRight(u.String(), "/")
	}

	apiPrefix := "rs"
	// Auto-detect dr for legacy containerized instances, port 18080, or 8-char hex tenant ID in path
	if strings.Contains(baseURL, ":18080") || strings.Contains(baseURL, "/dr") {
		apiPrefix = "dr"
	} else if u, err := url.Parse(baseURL); err == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		for _, part := range parts {
			if len(part) == 8 {
				isHex := true
				for _, ch := range part {
					if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
						isHex = false
						break
					}
				}
				if isHex {
					apiPrefix = "dr"
					break
				}
			}
		}
	}

	return &Client{
		BaseURL:    baseURL,
		APIPrefix:  apiPrefix,
		Token:      token,
		WSUsername: wsUser,
		WSPassword: wsPass,
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
	}
}

// SetAPIPrefix sets the API prefix (e.g. "rs" or "dr")
func (c *Client) SetAPIPrefix(prefix string) {
	c.APIPrefix = strings.Trim(prefix, "/")
}

// GetAPIPrefix returns the effective API prefix, defaulting to "rs"
func (c *Client) GetAPIPrefix() string {
	if c.APIPrefix != "" {
		return strings.Trim(c.APIPrefix, "/")
	}
	return "rs"
}

// Path returns the full normalized URL for a top-level REST endpoint (e.g. "login")
func (c *Client) Path(endpoint string) string {
	prefix := c.GetAPIPrefix()
	endpoint = strings.TrimPrefix(endpoint, "/")
	return fmt.Sprintf("%s/%s/%s", strings.TrimRight(c.BaseURL, "/"), prefix, endpoint)
}

// DomicPath returns the full normalized URL for a domic management endpoint
func (c *Client) DomicPath(endpoint string) string {
	return c.Path("domic/" + strings.TrimPrefix(endpoint, "/"))
}

// SetToken sets the authentication token
func (c *Client) SetToken(token string) {
	c.Token = token
}

// SetWSAuth sets the HTTP Basic Auth credentials for ingestion REST endpoints
func (c *Client) SetWSAuth(username, password string) {
	c.WSUsername = username
	c.WSPassword = password
}

// Do executes an HTTP request to the Domail API
func (c *Client) Do(ctx context.Context, method string, endpoint string, reqBody interface{}, respData interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	prefix := c.GetAPIPrefix()
	if strings.HasPrefix(endpoint, "/rs/") && prefix != "rs" {
		endpoint = "/" + prefix + "/" + strings.TrimPrefix(endpoint, "/rs/")
	} else if strings.HasPrefix(endpoint, "/dr/") && prefix != "dr" {
		endpoint = "/" + prefix + "/" + strings.TrimPrefix(endpoint, "/dr/")
	}

	url := c.BaseURL + endpoint
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.Token != "" {
		token := c.Token
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		req.Header.Set("Authorization", token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		if jsonErr := json.Unmarshal(respBytes, &apiErr); jsonErr == nil && apiErr.Status != 0 {
			return resp, &apiErr
		}
		return resp, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBytes))
	}

	if respData != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, respData); err != nil {
			return resp, fmt.Errorf("failed to unmarshal response into %T: %w (raw: %s)", respData, err, string(respBytes))
		}
	}

	return resp, nil
}

// IsAlive checks if the API service is alive (public endpoint)
func (c *Client) IsAlive(ctx context.Context) (*IsAliveResponse, error) {
	var res IsAliveResponse
	_, err := c.Do(ctx, http.MethodGet, "/rs/domic/isAlive", nil, &res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// DoInput executes an HTTP request to Domail's input REST ingestion service (/ws/domail-input-rest/...).
// It applies HTTP Basic Auth when WS credentials are configured, falling back to Bearer token.
func (c *Client) DoInput(ctx context.Context, method string, endpoint string, reqBody interface{}, respData interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	baseURL := strings.TrimRight(c.BaseURL, "/")
	reqPath := endpoint
	if strings.HasSuffix(baseURL, "/ws/domail-input-rest") {
		baseURL = strings.TrimSuffix(baseURL, "/ws/domail-input-rest")
	} else if strings.HasSuffix(baseURL, "/domail-input-rest") {
		baseURL = strings.TrimSuffix(baseURL, "/domail-input-rest")
		reqPath = strings.TrimPrefix(endpoint, "/ws")
	}

	url := baseURL + reqPath
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if c.WSUsername != "" || c.WSPassword != "" {
		req.SetBasicAuth(c.WSUsername, c.WSPassword)
	} else if c.Token != "" {
		token := c.Token
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		req.Header.Set("Authorization", token)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to %s failed: %w", url, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var restErr RestErrorResponse
		if jsonErr := json.Unmarshal(respBytes, &restErr); jsonErr == nil && (restErr.Message != "" || restErr.ResponseCode != "") {
			return resp, &restErr
		}
		var apiErr APIError
		if jsonErr := json.Unmarshal(respBytes, &apiErr); jsonErr == nil && apiErr.Status != 0 {
			return resp, &apiErr
		}
		return resp, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBytes))
	}

	if respData != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, respData); err != nil {
			return resp, fmt.Errorf("failed to unmarshal response into %T: %w (raw: %s)", respData, err, string(respBytes))
		}
	}

	return resp, nil
}
