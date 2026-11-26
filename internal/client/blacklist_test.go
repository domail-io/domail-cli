package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListBlacklist(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/blacklistListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req BlacklistListRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if req.Filter.ScenarioID == nil || *req.Filter.ScenarioID != 124 {
			t.Errorf("expected scenarioId 124, got %v", req.Filter.ScenarioID)
		}
		if req.Filter.InsertedFrom == nil || *req.Filter.InsertedFrom != "2026-10-12T00:00:00Z" {
			t.Errorf("expected insertedFrom 2026-10-12T00:00:00Z, got %v", req.Filter.InsertedFrom)
		}

		scID := int32(124)
		resp := BlacklistListResponse{
			Count: 1,
			Data: []BlacklistEntry{
				{
					ID:           99,
					Email:        "citizen@example.com",
					Blocked:      true,
					ScenarioID:   &scID,
					ScenarioName: "DailyNationPolls",
					Reason:       "Unsubscribe request",
					Inserted:     "2026-10-12T14:22:10Z",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	scID := int32(124)
	since := "2026-10-12T00:00:00Z"
	blocked := true

	res, err := c.ListBlacklist(context.Background(), &BlacklistListRequest{
		Limit: 50,
		Start: 0,
		Filter: BlacklistRequestFilter{
			ScenarioID:   &scID,
			InsertedFrom: &since,
			Blocked:      &blocked,
			Type:         "SCENARIO",
		},
	})
	if err != nil {
		t.Fatalf("ListBlacklist failed: %v", err)
	}
	if res.Count != 1 || len(res.Data) != 1 {
		t.Fatalf("expected 1 record, got %+v", res)
	}
	if res.Data[0].Email != "citizen@example.com" {
		t.Errorf("expected email citizen@example.com, got %s", res.Data[0].Email)
	}
}

func TestCheckBlacklist_Blocked(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scID := int32(124)
		resp := BlacklistListResponse{
			Count: 1,
			Data: []BlacklistEntry{
				{
					ID:           101,
					Email:        "optout@example.com",
					Blocked:      true,
					ScenarioID:   &scID,
					Reason:       "RFC 8058 One-Click",
					Inserted:     "2026-10-12T10:00:00Z",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	scID := int32(124)
	isBlocked, entry, err := c.CheckBlacklist(context.Background(), "optout@example.com", &scID)
	if err != nil {
		t.Fatalf("CheckBlacklist failed: %v", err)
	}
	if !isBlocked || entry == nil {
		t.Fatalf("expected email to be blocked, got isBlocked=%v entry=%+v", isBlocked, entry)
	}
	if entry.Reason != "RFC 8058 One-Click" {
		t.Errorf("unexpected reason: %s", entry.Reason)
	}
}

func TestCheckBlacklist_NotBlocked(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := BlacklistListResponse{
			Count: 0,
			Data:  []BlacklistEntry{},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	scID := int32(124)
	isBlocked, entry, err := c.CheckBlacklist(context.Background(), "clean@example.com", &scID)
	if err != nil {
		t.Fatalf("CheckBlacklist failed: %v", err)
	}
	if isBlocked || entry != nil {
		t.Fatalf("expected email not to be blocked, got isBlocked=%v entry=%+v", isBlocked, entry)
	}
}

func TestListCommunications_DeliveryState(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req EmailListRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		if req.Filter.DeliveryState == nil || *req.Filter.DeliveryState != 19 {
			t.Errorf("expected deliveryState 19, got %v", req.Filter.DeliveryState)
		}

		resp := EmailListResponse{
			Count: 1,
			Data: []EmailRequestEntry{
				{
					ID:            5496301,
					Address:       "voter@example.com",
					Scenario:      "DailyNationPolls",
					DeliveryState: "DELIVERY_SEEN",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	dState := 19
	res, err := c.ListCommunications(context.Background(), &EmailListRequest{
		Limit: 50,
		Start: 0,
		Filter: EmailRequestFilter{
			DeliveryState: &dState,
		},
	})
	if err != nil {
		t.Fatalf("ListCommunications failed: %v", err)
	}
	if res.Count != 1 || res.Data[0].DeliveryState != "DELIVERY_SEEN" {
		t.Errorf("unexpected response: %+v", res)
	}
}
