package client

import (
	"context"
	"fmt"
	"net/http"
)

// ListScripts calls POST /rs/domic/scriptListRequest
func (c *Client) ListScripts(ctx context.Context, req *ScriptListRequest) (*ScriptListResponse, error) {
	var resp ScriptListResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/scriptListRequest", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetScript calls GET /rs/domic/script/{id}
func (c *Client) GetScript(ctx context.Context, id int64) (*Script, error) {
	var resp Script
	endpoint := fmt.Sprintf("/rs/domic/script/%d", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateScript calls PUT /rs/domic/script
func (c *Client) CreateScript(ctx context.Context, script *NewScript) (*Script, error) {
	var resp Script
	_, err := c.Do(ctx, http.MethodPut, "/rs/domic/script", script, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateScript calls POST /rs/domic/script/{id}
func (c *Client) UpdateScript(ctx context.Context, id int64, script *NewScript) (*Script, error) {
	var resp Script
	endpoint := fmt.Sprintf("/rs/domic/script/%d", id)
	_, err := c.Do(ctx, http.MethodPost, endpoint, script, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteScript calls DELETE /rs/domic/script/{id}
func (c *Client) DeleteScript(ctx context.Context, id int64) error {
	endpoint := fmt.Sprintf("/rs/domic/script/%d", id)
	_, err := c.Do(ctx, http.MethodDelete, endpoint, nil, nil)
	return err
}
