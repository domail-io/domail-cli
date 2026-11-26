package client

import (
	"context"
	"fmt"
	"net/http"
)

// CreateTemplate calls PUT /rs/domic/template
func (c *Client) CreateTemplate(ctx context.Context, template *NewTemplateDetail) (*TemplateDetailInformation, error) {
	var resp TemplateDetailInformation
	_, err := c.Do(ctx, http.MethodPut, "/rs/domic/template", template, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTemplate calls GET /rs/domic/template/{templateKey}
func (c *Client) GetTemplate(ctx context.Context, templateKey int64) (*TemplateDetailInformation, error) {
	var resp TemplateDetailInformation
	endpoint := fmt.Sprintf("/rs/domic/template/%d", templateKey)
	_, err := c.Do(ctx, http.MethodGet, endpoint, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateTemplate calls POST /rs/domic/template/{templateKey}
func (c *Client) UpdateTemplate(ctx context.Context, templateKey int64, update *TemplateDetailUpdate) (*TemplateDetailInformation, error) {
	if update != nil {
		if update.AdditionalTables == nil {
			update.AdditionalTables = []TemplateAdditionalTable{}
		}
		if update.Attachments == nil {
			update.Attachments = []TemplateAttachment{}
		}
	}
	var resp TemplateDetailInformation
	endpoint := fmt.Sprintf("/rs/domic/template/%d", templateKey)
	_, err := c.Do(ctx, http.MethodPost, endpoint, update, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteTemplate calls DELETE /rs/domic/template/{templateKey}
func (c *Client) DeleteTemplate(ctx context.Context, templateKey int64) error {
	endpoint := fmt.Sprintf("/rs/domic/template/%d", templateKey)
	_, err := c.Do(ctx, http.MethodDelete, endpoint, nil, nil)
	return err
}

// ValidateTemplate calls POST /rs/domic/template/{templateKey}/validate
func (c *Client) ValidateTemplate(ctx context.Context, templateKey int64, update *TemplateDetailUpdate) (*ValidationResponse, error) {
	if update != nil {
		if update.AdditionalTables == nil {
			update.AdditionalTables = []TemplateAdditionalTable{}
		}
		if update.Attachments == nil {
			update.Attachments = []TemplateAttachment{}
		}
	}
	var resp ValidationResponse
	endpoint := fmt.Sprintf("/rs/domic/template/%d/validate", templateKey)
	_, err := c.Do(ctx, http.MethodPost, endpoint, update, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListTemplates calls POST /rs/domic/templateListRequest
func (c *Client) ListTemplates(ctx context.Context, req *TemplateListRequest) (*TemplateListResponse, error) {
	if req == nil {
		req = &TemplateListRequest{}
	}
	if req.Filter == nil {
		req.Filter = &TemplateRequestFilter{}
	}
	var resp TemplateListResponse
	_, err := c.Do(ctx, http.MethodPost, "/rs/domic/templateListRequest", req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// DuplicateTemplate calls POST /rs/domic/template/{templateKey}/duplicate
func (c *Client) DuplicateTemplate(ctx context.Context, templateKey int64, req *DuplicateRequest) (*DuplicateResponse, error) {
	var resp DuplicateResponse
	endpoint := fmt.Sprintf("/rs/domic/template/%d/duplicate", templateKey)
	_, err := c.Do(ctx, http.MethodPost, endpoint, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// UploadTemplateFile calls POST /rs/domic/templateFile/{templateKey}
func (c *Client) UploadTemplateFile(ctx context.Context, templateKey int64, req *TemplateFileRequest) (*TemplateFileResponse, error) {
	var resp TemplateFileResponse
	endpoint := fmt.Sprintf("/rs/domic/templateFile/%d", templateKey)
	_, err := c.Do(ctx, http.MethodPost, endpoint, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// AnalyzeTemplateFile calls POST /rs/domic/templateFile/{templateKey}/{uri}/analyze
func (c *Client) AnalyzeTemplateFile(ctx context.Context, templateKey int64, uri string, req *TemplateFileAnalyzeRequest) (*TemplateFileAnalyzeResponse, error) {
	var resp TemplateFileAnalyzeResponse
	endpoint := fmt.Sprintf("/rs/domic/templateFile/%d/%s/analyze", templateKey, uri)
	_, err := c.Do(ctx, http.MethodPost, endpoint, req, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}
