package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetCommunicationPreview_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rs/domic/emailRequest/123/preview/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		resp := PreviewInfo{
			Subject:   "Your Order Confirmation",
			HTMLText:  "<h1>Thank you!</h1>",
			PlainText: "Thank you for your order.",
			AttachmentList: []AttachmentInfo{
				{
					Filename: "invoice.pdf",
					MimeType: "application/pdf",
					Size:     1024,
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.GetCommunicationPreview(context.Background(), 123, 1)
	if err != nil {
		t.Fatalf("GetCommunicationPreview failed: %v", err)
	}

	if res.Subject != "Your Order Confirmation" {
		t.Errorf("expected subject 'Your Order Confirmation', got %q", res.Subject)
	}
	if res.HTMLText != "<h1>Thank you!</h1>" {
		t.Errorf("expected htmlText '<h1>Thank you!</h1>', got %q", res.HTMLText)
	}
	if len(res.AttachmentList) != 1 || res.AttachmentList[0].Filename != "invoice.pdf" {
		t.Errorf("unexpected attachments: %+v", res.AttachmentList)
	}
}

func TestGetCommunicationPreview_Fallback(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rs/domic/emailRequest/123/preview/2" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path == "/rs/domic/getPreviewHtmlText" {
			if r.Method != http.MethodPost {
				t.Errorf("unexpected method on fallback: %s", r.Method)
			}
			var payload IdRunid
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("failed to decode IdRunid: %v", err)
			}
			if payload.ID != 123 || payload.Runid != 2 {
				t.Errorf("unexpected payload: %+v", payload)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"htmlText": "<p>Rendered from fallback</p>",
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	c := New(ts.URL, "mock-token")
	res, err := c.GetCommunicationPreview(context.Background(), 123, 2)
	if err != nil {
		t.Fatalf("GetCommunicationPreview fallback failed: %v", err)
	}

	if res.HTMLText != "<p>Rendered from fallback</p>" {
		t.Errorf("expected fallback htmlText, got %q", res.HTMLText)
	}
}
