package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListScripts(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/scriptListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		resp := ScriptListResponse{
			Count: 1,
			Data: []ScriptEntry{
				{
					ID:          201,
					Name:        "EmailProcessor",
					Description: "Processes inbound emails",
					SaveToCoar:  false,
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.ListScripts(context.Background(), &ScriptListRequest{
		Limit: 10,
		Start: 0,
	})
	if err != nil {
		t.Fatalf("ListScripts failed: %v", err)
	}
	if res.Count != 1 || len(res.Data) != 1 {
		t.Fatalf("unexpected count or data length: %+v", res)
	}
	if res.Data[0].Name != "EmailProcessor" {
		t.Errorf("expected script name EmailProcessor, got %s", res.Data[0].Name)
	}
}

func TestGetScript(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/script/201" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		resp := Script{
			ID:          201,
			Name:        "EmailProcessor",
			Description: "Processes inbound emails",
			Script:      "println 'hello world'",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	sc, err := c.GetScript(context.Background(), 201)
	if err != nil {
		t.Fatalf("GetScript failed: %v", err)
	}
	if sc.Script != "println 'hello world'" {
		t.Errorf("expected script content, got %s", sc.Script)
	}
}

func TestCreateScript(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/script" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var sc NewScript
		if err := json.NewDecoder(r.Body).Decode(&sc); err != nil {
			t.Errorf("failed to decode script: %v", err)
		}
		if sc.Name != "MyScript" {
			t.Errorf("expected name MyScript, got %s", sc.Name)
		}
		if sc.Script != "return true" {
			t.Errorf("expected script content, got %s", sc.Script)
		}

		resp := Script{
			ID:     205,
			Name:   sc.Name,
			Script: sc.Script,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.CreateScript(context.Background(), &NewScript{
		Name:   "MyScript",
		Script: "return true",
	})
	if err != nil {
		t.Fatalf("CreateScript failed: %v", err)
	}
	if res.ID != 205 {
		t.Errorf("expected ID 205, got %d", res.ID)
	}
}

func TestDeleteScript(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/script/205" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	if err := c.DeleteScript(context.Background(), 205); err != nil {
		t.Fatalf("DeleteScript failed: %v", err)
	}
}
