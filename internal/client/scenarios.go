package client

import (
	"context"
	"fmt"
	"net/http"
)

// ListScenarios calls POST /rs/domic/scenarioListRequest
func (c *Client) ListScenarios(ctx context.Context, req *ScenarioListRequest) (*ScenarioListResponse, error) {
	var resp ScenarioListResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/scenarioListRequest", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetScenario calls GET /rs/domic/scenario/{id}
func (c *Client) GetScenario(ctx context.Context, id int64) (*Scenario, error) {
	var resp Scenario
	endpoint := fmt.Sprintf("/rs/domic/scenario/%d", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateScenario calls PUT /rs/domic/scenario
func (c *Client) CreateScenario(ctx context.Context, scenario *NewScenario) (*Scenario, error) {
	var resp Scenario
	_, err := c.Do(ctx, http.MethodPut, "/rs/domic/scenario", scenario, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateScenario calls POST /rs/domic/scenario/{id}
func (c *Client) UpdateScenario(ctx context.Context, id int64, scenario *EditScenario) (*Scenario, error) {
	var resp Scenario
	endpoint := fmt.Sprintf("/rs/domic/scenario/%d", id)
	_, err := c.Do(ctx, http.MethodPost, endpoint, scenario, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteScenario calls DELETE /rs/domic/scenario/{id}
func (c *Client) DeleteScenario(ctx context.Context, id int64) error {
	endpoint := fmt.Sprintf("/rs/domic/scenario/%d", id)
	_, err := c.Do(ctx, http.MethodDelete, endpoint, nil, nil)
	return err
}

// GetAvailableConstants calls GET /rs/domic/scenario/constants
func (c *Client) GetAvailableConstants(ctx context.Context) ([]ConstantDefinition, error) {
	var resp []ConstantDefinition
	_, err := c.Do(ctx, http.MethodGet, "/rs/domic/scenario/constants", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetScenarioConstants calls GET /rs/domic/scenario/{id}/constants
func (c *Client) GetScenarioConstants(ctx context.Context, scenarioID int64) ([]ScenarioConstant, error) {
	var resp []ScenarioConstant
	endpoint := fmt.Sprintf("/rs/domic/scenario/%d/constants", scenarioID)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// SetScenarioConstants calls POST /rs/domic/scenario/{id}/constants
func (c *Client) SetScenarioConstants(ctx context.Context, scenarioID int64, constants []ScenarioConstant) ([]ScenarioConstant, error) {
	var resp []ScenarioConstant
	endpoint := fmt.Sprintf("/rs/domic/scenario/%d/constants", scenarioID)
	_, err := c.Do(ctx, http.MethodPost, endpoint, constants, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
