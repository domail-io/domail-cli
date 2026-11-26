package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req NewTemplateDetail
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.Name != "WelcomeEmail" {
			t.Errorf("expected name WelcomeEmail, got %s", req.Name)
		}

		id := int64(101)
		ver := int32(1)
		resp := TemplateDetailInformation{
			ID:          &id,
			Version:     &ver,
			Name:        req.Name,
			Description: req.Description,
			BodyHTML:    "<h1>Welcome!</h1>",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.CreateTemplate(context.Background(), &NewTemplateDetail{
		Name:        "WelcomeEmail",
		Description: "New user welcome onboarding email",
	})
	if err != nil {
		t.Fatalf("CreateTemplate failed: %v", err)
	}
	if *res.ID != 101 || res.Name != "WelcomeEmail" {
		t.Errorf("unexpected response: %+v", res)
	}
}

func TestGetTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template/101" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		id := int64(101)
		ver := int32(1)
		resp := TemplateDetailInformation{
			ID:          &id,
			Version:     &ver,
			Name:        "WelcomeEmail",
			Description: "Welcome template description",
			BodyHTML:    "<p>Hello ${name}</p>",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.GetTemplate(context.Background(), 101)
	if err != nil {
		t.Fatalf("GetTemplate failed: %v", err)
	}
	if *res.ID != 101 || res.BodyHTML != "<p>Hello ${name}</p>" {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestUpdateTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template/101" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req TemplateDetailUpdate
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.Name != "UpdatedWelcomeEmail" {
			t.Errorf("expected name UpdatedWelcomeEmail, got %s", req.Name)
		}

		id := int64(101)
		ver := int32(2)
		resp := TemplateDetailInformation{
			ID:          &id,
			Version:     &ver,
			Name:        req.Name,
			Description: req.Description,
			BodyHTML:    req.BodyHTML,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.UpdateTemplate(context.Background(), 101, &TemplateDetailUpdate{
		Name:        "UpdatedWelcomeEmail",
		Description: "Updated description",
		BodyHTML:    "<p>Hello ${name} updated</p>",
	})
	if err != nil {
		t.Fatalf("UpdateTemplate failed: %v", err)
	}
	if *res.Version != 2 || res.Name != "UpdatedWelcomeEmail" {
		t.Errorf("unexpected response: %+v", res)
	}
}

func TestDeleteTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template/101" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	err := c.DeleteTemplate(context.Background(), 101)
	if err != nil {
		t.Fatalf("DeleteTemplate failed: %v", err)
	}
}

func TestValidateTemplate(t *testing.T) {
	t.Run("Valid Template", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/rs/domic/template/101/validate" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if r.Method != http.MethodPost {
				t.Errorf("unexpected method: %s", r.Method)
			}

			resp := ValidationResponse{
				Valid:   true,
				Message: "Template is syntactically valid",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer ts.Close()

		c := New(ts.URL, "mock-token")
		res, err := c.ValidateTemplate(context.Background(), 101, &TemplateDetailUpdate{
			Name:     "ValidTemplate",
			BodyHTML: "<h1>Valid ${user}</h1>",
		})
		if err != nil {
			t.Fatalf("ValidateTemplate failed: %v", err)
		}
		if !res.Valid {
			t.Errorf("expected valid=true, got false: %s", res.Message)
		}
	})

	t.Run("Invalid Template Syntax", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			resp := ValidationResponse{
				Valid:   false,
				Message: "FreeMarker parse error: unclosed tag <#if>",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		}))
		defer ts.Close()

		c := New(ts.URL, "mock-token")
		res, err := c.ValidateTemplate(context.Background(), 101, &TemplateDetailUpdate{
			Name:     "InvalidTemplate",
			BodyHTML: "<#if condition>Hello",
		})
		if err != nil {
			t.Fatalf("ValidateTemplate failed: %v", err)
		}
		if res.Valid {
			t.Errorf("expected valid=false, got true")
		}
		if res.Message != "FreeMarker parse error: unclosed tag <#if>" {
			t.Errorf("unexpected message: %s", res.Message)
		}
	})
}

func TestListTemplates(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/templateListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		resp := TemplateListResponse{
			Count: 1,
			Data: []TemplateEntry{
				{
					ID:          101,
					Name:        "WelcomeEmail",
					Description: "Onboarding email",
					Created:     "2026-09-20T10:00:00Z",
					CreatedBy:   "admin",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.ListTemplates(context.Background(), &TemplateListRequest{
		Start: 0,
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("ListTemplates failed: %v", err)
	}
	if res.Count != 1 || len(res.Data) != 1 {
		t.Fatalf("unexpected count or data: %+v", res)
	}
	if res.Data[0].Name != "WelcomeEmail" {
		t.Errorf("expected WelcomeEmail, got %s", res.Data[0].Name)
	}
}

func TestDuplicateTemplate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/template/101/duplicate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req DuplicateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		if req.Name != "WelcomeEmail_Copy" {
			t.Errorf("expected WelcomeEmail_Copy, got %s", req.Name)
		}

		resp := DuplicateResponse{
			NewID: 102,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.DuplicateTemplate(context.Background(), 101, &DuplicateRequest{
		Name: "WelcomeEmail_Copy",
	})
	if err != nil {
		t.Fatalf("DuplicateTemplate failed: %v", err)
	}
	if res.NewID != 102 {
		t.Errorf("expected newId=102, got %d", res.NewID)
	}
}
