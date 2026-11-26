package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListCommunications calls POST /rs/domic/emailListRequest
func (c *Client) ListCommunications(ctx context.Context, req *EmailListRequest) (*EmailListResponse, error) {
	var resp EmailListResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/emailListRequest", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCommunicationDetail calls GET /rs/domic/emailRequest/{id}/detail
func (c *Client) GetCommunicationDetail(ctx context.Context, id int64) (*EmailRequestDetail, error) {
	var resp EmailRequestDetail
	endpoint := fmt.Sprintf("/rs/domic/emailRequest/%d/detail", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCommunicationTrackLinks calls GET /rs/domic/emailRequest/{id}/trackLinks
func (c *Client) GetCommunicationTrackLinks(ctx context.Context, id int64) ([]TrackLink, error) {
	var resp []TrackLink
	endpoint := fmt.Sprintf("/rs/domic/emailRequest/%d/trackLinks", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetTrackLinkCaller calls GET /rs/domic/trackLinkCaller/{id}
func (c *Client) GetTrackLinkCaller(ctx context.Context, id int64) (map[string]interface{}, error) {
	var resp map[string]interface{}
	endpoint := fmt.Sprintf("/rs/domic/trackLinkCaller/%d", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCommunicationLogs calls GET /rs/domic/emailRequest/{id}/logs
func (c *Client) GetCommunicationLogs(ctx context.Context, id int64) ([]ExecutionLog, error) {
	var resp []ExecutionLog
	endpoint := fmt.Sprintf("/rs/domic/emailRequest/%d/logs", id)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCommunicationOriginal calls GET /rs/domic/emailRequest/{id}/original
func (c *Client) GetCommunicationOriginal(ctx context.Context, id int64) (string, error) {
	var raw interface{}
	endpoint := fmt.Sprintf("/rs/domic/emailRequest/%d/original", id)
	httpResp, err := c.Do(ctx, http.MethodGet, endpoint, nil, &raw)
	if err != nil {
		return "", err
	}
	_ = httpResp
	switch v := raw.(type) {
	case string:
		return v, nil
	default:
		data, _ := json.MarshalIndent(raw, "", "  ")
		return string(data), nil
	}
}

// --- Ingestion REST API (/ws/domail-input-rest/) Client Methods ---

// SendEmailSimple calls POST /ws/domail-input-rest/email/send
func (c *Client) SendEmailSimple(ctx context.Context, req *EmailSendRequest) (*CommunicationID, error) {
	var resp CommunicationID
	_, err := c.DoInput(ctx, http.MethodPost, "/ws/domail-input-rest/email/send", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// SendEmail is an alias for SendEmailSimple
func (c *Client) SendEmail(ctx context.Context, req *EmailSendRequest) (*CommunicationID, error) {
	return c.SendEmailSimple(ctx, req)
}

// SendEmailAdvanced calls POST /ws/domail-input-rest/email/sendAdvanced (with fallback to /email/send/advanced)
func (c *Client) SendEmailAdvanced(ctx context.Context, req *EmailSendAdvancedRequest) (*CommunicationID, error) {
	var resp CommunicationID
	httpResp, err := c.DoInput(ctx, http.MethodPost, "/ws/domail-input-rest/email/sendAdvanced", req, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			var fallbackResp CommunicationID
			fallbackHTTPResp, fallbackErr := c.DoInput(ctx, http.MethodPost, "/ws/domail-input-rest/email/send/advanced", req, &fallbackResp)
			if fallbackErr == nil {
				return &fallbackResp, nil
			}
			if fallbackHTTPResp == nil || fallbackHTTPResp.StatusCode != http.StatusNotFound {
				return nil, fallbackErr
			}
		}
		return nil, err
	}
	return &resp, nil
}

// SendEmailWithTemplate calls POST /ws/domail-input-rest/email/sendWithTemplate (with fallback to /email/sendWithTemplate)
func (c *Client) SendEmailWithTemplate(ctx context.Context, req *EmailSendWithTemplateRequest) (*CommunicationTemplateID, error) {
	var resp CommunicationTemplateID
	httpResp, err := c.DoInput(ctx, http.MethodPost, "/ws/domail-input-rest/email/sendWithTemplate", req, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			var fallbackResp CommunicationTemplateID
			fallbackHTTPResp, fallbackErr := c.DoInput(ctx, http.MethodPost, "/email/sendWithTemplate", req, &fallbackResp)
			if fallbackErr == nil {
				return &fallbackResp, nil
			}
			if fallbackHTTPResp == nil || fallbackHTTPResp.StatusCode != http.StatusNotFound {
				return nil, fallbackErr
			}
		}
		return nil, err
	}
	return &resp, nil
}

// SendEmailWithTemplateAdvanced calls POST /ws/domail-input-rest/email/sendWithTemplateAdvanced (with fallback to /email/sendWithTemplateAdvanced)
func (c *Client) SendEmailWithTemplateAdvanced(ctx context.Context, req *EmailSendWithTemplateAdvancedRequest) (*CommunicationTemplateID, error) {
	var resp CommunicationTemplateID
	httpResp, err := c.DoInput(ctx, http.MethodPost, "/ws/domail-input-rest/email/sendWithTemplateAdvanced", req, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			var fallbackResp CommunicationTemplateID
			fallbackHTTPResp, fallbackErr := c.DoInput(ctx, http.MethodPost, "/email/sendWithTemplateAdvanced", req, &fallbackResp)
			if fallbackErr == nil {
				return &fallbackResp, nil
			}
			if fallbackHTTPResp == nil || fallbackHTTPResp.StatusCode != http.StatusNotFound {
				return nil, fallbackErr
			}
		}
		return nil, err
	}
	return &resp, nil
}

// GetInputCommunicationState calls GET /ws/domail-input-rest/communication/{id}/state (with fallback to /communication/id/{id}/state)
func (c *Client) GetInputCommunicationState(ctx context.Context, id int64) (*CommunicationStateType, error) {
	var resp CommunicationStateType
	primaryPath := fmt.Sprintf("/ws/domail-input-rest/communication/%d/state", id)
	httpResp, err := c.DoInput(ctx, http.MethodGet, primaryPath, nil, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			fallbackPath := fmt.Sprintf("/ws/domail-input-rest/communication/id/%d/state", id)
			var fallbackResp CommunicationStateType
			fallbackHTTPResp, fallbackErr := c.DoInput(ctx, http.MethodGet, fallbackPath, nil, &fallbackResp)
			if fallbackErr == nil {
				return &fallbackResp, nil
			}
			if fallbackHTTPResp == nil || fallbackHTTPResp.StatusCode != http.StatusNotFound {
				return nil, fallbackErr
			}
		}
		return nil, err
	}
	return &resp, nil
}

// GetInputCommunicationDetail calls GET /ws/domail-input-rest/communication/{id}/detail (with fallback to /communication/id/{id}/detail)
func (c *Client) GetInputCommunicationDetail(ctx context.Context, id int64) (*InputCommunicationDetail, error) {
	var resp InputCommunicationDetail
	primaryPath := fmt.Sprintf("/ws/domail-input-rest/communication/%d/detail", id)
	httpResp, err := c.DoInput(ctx, http.MethodGet, primaryPath, nil, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			fallbackPath := fmt.Sprintf("/ws/domail-input-rest/communication/id/%d/detail", id)
			var fallbackResp InputCommunicationDetail
			fallbackHTTPResp, fallbackErr := c.DoInput(ctx, http.MethodGet, fallbackPath, nil, &fallbackResp)
			if fallbackErr == nil {
				return &fallbackResp, nil
			}
			if fallbackHTTPResp == nil || fallbackHTTPResp.StatusCode != http.StatusNotFound {
				return nil, fallbackErr
			}
		}
		return nil, err
	}
	return &resp, nil
}

// GetInputCommunicationStateByExtID calls GET /ws/domail-input-rest/communication/extid/{extId}/state
func (c *Client) GetInputCommunicationStateByExtID(ctx context.Context, extID string) ([]CommunicationStateType, error) {
	var resp []CommunicationStateType
	path := fmt.Sprintf("/ws/domail-input-rest/communication/extid/%s/state", url.PathEscape(extID))
	_, err := c.DoInput(ctx, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetInputCommunicationDetailByExtID calls GET /ws/domail-input-rest/communication/extid/{extId}/detail
func (c *Client) GetInputCommunicationDetailByExtID(ctx context.Context, extID string) ([]InputCommunicationDetail, error) {
	var resp []InputCommunicationDetail
	path := fmt.Sprintf("/ws/domail-input-rest/communication/extid/%s/detail", url.PathEscape(extID))
	_, err := c.DoInput(ctx, http.MethodGet, path, nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCommunicationPreview calls GET /rs/domic/emailRequest/{id}/preview/{runId} (with fallback to POST /rs/domic/getPreviewHtmlText)
func (c *Client) GetCommunicationPreview(ctx context.Context, id int64, runID int) (*PreviewInfo, error) {
	if runID <= 0 {
		runID = 1
	}
	var resp PreviewInfo
	endpoint := fmt.Sprintf("/rs/domic/emailRequest/%d/preview/%d", id, runID)
	httpResp, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == http.StatusNotFound {
			// Fallback to POST /rs/domic/getPreviewHtmlText
			fallbackPayload := &IdRunid{
				ID:    id,
				Runid: int64(runID),
			}
			var fallbackRaw map[string]interface{}
			_, fallbackErr := c.Do(ctx, http.MethodPost, "/rs/domic/getPreviewHtmlText", fallbackPayload, &fallbackRaw)
			if fallbackErr == nil {
				htmlStr, _ := fallbackRaw["htmlText"].(string)
				if htmlStr == "" {
					if rawText, ok := fallbackRaw["html"].(string); ok {
						htmlStr = rawText
					}
				}
				return &PreviewInfo{
					HTMLText: htmlStr,
				}, nil
			}
		}
		return nil, err
	}
	return &resp, nil
}

// ParseDeliveryState converts an integer code or string alias (SEEN, CONFIRMED, etc.) to the numeric delivery state ID
func ParseDeliveryState(s string) (int, error) {
	s = strings.TrimSpace(s)
	if num, err := strconv.Atoi(s); err == nil {
		return num, nil
	}
	switch strings.ToUpper(s) {
	case "NONE", "DELIVERY_NONE":
		return 16, nil
	case "UNKNOWN", "DELIVERY_UNKNOWN":
		return 17, nil
	case "CONFIRMED", "DELIVERY_CONFIRMED":
		return 18, nil
	case "SEEN", "DELIVERY_SEEN":
		return 19, nil
	case "FAILED", "DELIVERY_FAILED":
		return 15, nil
	case "AMBIGUOUS", "DELIVERY_AMBIGUOUS":
		return 20, nil
	case "TMP_FAILED", "DELIVERY_TMP_FAILED":
		return 23, nil
	default:
		return 0, fmt.Errorf("unknown delivery state '%s' (supported: 15, 16, 17, 18, 19, 20, 23, NONE, UNKNOWN, CONFIRMED, SEEN, FAILED, AMBIGUOUS)", s)
	}
}
