package client

import (
	"context"
	"net/http"
)

// GetTrackLinkUserOpensChart calls POST /rs/domic/dashboardTrackLinkUserOpens/chart
func (c *Client) GetTrackLinkUserOpensChart(ctx context.Context, req *DashboardTrackLinkUserOpensChartRequest) (*DashboardTrackLinkUserOpensChartResponse, error) {
	var resp DashboardTrackLinkUserOpensChartResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/dashboardTrackLinkUserOpens/chart", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateDashboardData calls POST /rs/domic/dashboard/updateData
func (c *Client) UpdateDashboardData(ctx context.Context, from, to string) error {
	req := DashboardUpdateDataRequest{
		From: from,
		To:   to,
	}
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/dashboard/updateData", req, nil)
	return err
}
