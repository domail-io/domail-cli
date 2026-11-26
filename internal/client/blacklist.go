package client

import (
	"context"
	"net/http"
	"strings"
)

// ListBlacklist calls POST /rs/domic/blacklistListRequest
func (c *Client) ListBlacklist(ctx context.Context, req *BlacklistListRequest) (*BlacklistListResponse, error) {
	var resp BlacklistListResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/blacklistListRequest", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheckBlacklist checks if an email address is blacklisted globally or for a specific scenario
func (c *Client) CheckBlacklist(ctx context.Context, email string, scenarioID *int32) (bool, *BlacklistEntry, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	blocked := true
	req := &BlacklistListRequest{
		Limit: 10,
		Start: 0,
		Filter: BlacklistRequestFilter{
			Email:   normEmail,
			Blocked: &blocked,
			Type:    "ALL",
		},
	}
	if scenarioID != nil {
		req.Filter.ScenarioID = scenarioID
	}

	resp, err := c.ListBlacklist(ctx, req)
	if err != nil {
		return false, nil, err
	}

	for i := range resp.Data {
		entry := &resp.Data[i]
		if strings.EqualFold(entry.Email, normEmail) && entry.Blocked {
			if scenarioID == nil || entry.ScenarioID == nil || *entry.ScenarioID == *scenarioID {
				return true, entry, nil
			}
		}
	}

	return false, nil, nil
}
