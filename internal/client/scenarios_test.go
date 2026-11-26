package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListScenarios(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/scenarioListRequest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req ScenarioListRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("failed to decode request body: %v", err)
		}
		if req.Limit != 10 {
			t.Errorf("expected limit 10, got %d", req.Limit)
		}

		resp := ScenarioListResponse{
			Count: 1,
			Data: []ScenarioEntry{
				{
					ID:       101,
					Scenario: "Default_REST",
					Enabled:  true,
					Type:     "STANDARD",
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.ListScenarios(context.Background(), &ScenarioListRequest{
		Limit: 10,
		Start: 0,
	})
	if err != nil {
		t.Fatalf("ListScenarios failed: %v", err)
	}
	if res.Count != 1 || len(res.Data) != 1 {
		t.Fatalf("unexpected count or data length: %+v", res)
	}
	if res.Data[0].Scenario != "Default_REST" {
		t.Errorf("expected scenario Default_REST, got %s", res.Data[0].Scenario)
	}
}

func TestCreateScenario(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/scenario" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var sc NewScenario
		if err := json.NewDecoder(r.Body).Decode(&sc); err != nil {
			t.Errorf("failed to decode scenario: %v", err)
		}
		if sc.Scenario != "New_Scenario" {
			t.Errorf("expected scenario New_Scenario, got %s", sc.Scenario)
		}

		resp := Scenario{
			ID:       105,
			Scenario: sc.Scenario,
			Type:     sc.Type,
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	created, err := c.CreateScenario(context.Background(), &NewScenario{
		Scenario: "New_Scenario",
		Type:     "STANDARD",
		ScriptID: 1,
	})
	if err != nil {
		t.Fatalf("CreateScenario failed: %v", err)
	}
	if created.ID != 105 {
		t.Errorf("expected ID 105, got %d", created.ID)
	}
}

func TestDeleteScenario(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/scenario/105" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	if err := c.DeleteScenario(context.Background(), 105); err != nil {
		t.Fatalf("DeleteScenario failed: %v", err)
	}
}

func TestScenarioConstants(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/rs/domic/scenario/constants" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]ConstantDefinition{
				{Name: "from.address", DefaultValue: "default@domail.io", DisplayName: "From Address"},
			})
		case r.URL.Path == "/rs/domic/scenario/105/constants" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]ScenarioConstant{
				{Name: "from.address", Value: "test@domail.io"},
			})
		case r.URL.Path == "/rs/domic/scenario/105/constants" && r.Method == http.MethodPost:
			var toSet []ScenarioConstant
			if err := json.NewDecoder(r.Body).Decode(&toSet); err != nil {
				t.Errorf("failed to decode constants body: %v", err)
			}
			_ = json.NewEncoder(w).Encode(toSet)
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	defs, err := c.GetAvailableConstants(context.Background())
	if err != nil || len(defs) != 1 || defs[0].Name != "from.address" {
		t.Fatalf("unexpected GetAvailableConstants: %+v, err: %v", defs, err)
	}

	constants, err := c.GetScenarioConstants(context.Background(), 105)
	if err != nil || len(constants) != 1 || constants[0].Value != "test@domail.io" {
		t.Fatalf("unexpected GetScenarioConstants: %+v, err: %v", constants, err)
	}

	updated, err := c.SetScenarioConstants(context.Background(), 105, []ScenarioConstant{
		{Name: "from.address", Value: "new@domail.io"},
	})
	if err != nil || len(updated) != 1 || updated[0].Value != "new@domail.io" {
		t.Fatalf("unexpected SetScenarioConstants: %+v, err: %v", updated, err)
	}
}
