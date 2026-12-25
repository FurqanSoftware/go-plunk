package plunk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestCreateCampaign(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/campaigns" {
			t.Errorf("path = %s, want /campaigns", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if req["name"] != "Launch" {
			t.Errorf("name = %v, want Launch", req["name"])
		}
		if req["audienceType"] != "FILTERED" {
			t.Errorf("audienceType = %v, want FILTERED", req["audienceType"])
		}
		if req["type"] != "HEADLESS" {
			t.Errorf("type = %v, want HEADLESS", req["type"])
		}
		cond, _ := req["audienceCondition"].(map[string]any)
		if cond["logic"] != "AND" {
			t.Errorf("audienceCondition = %v, want the condition", req["audienceCondition"])
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"id":          "camp1",
				"name":        "Launch",
				"subject":     "We're live!",
				"type":        "HEADLESS",
				"status":      "DRAFT",
				"scheduledAt": nil,
			},
		})
	})

	resp, err := c.CreateCampaign(context.Background(), &CreateCampaignRequest{
		Name:         "Launch",
		Subject:      "We're live!",
		Body:         "<h1>Hello</h1>",
		From:         "hello@acme.com",
		AudienceType: AudienceFiltered,
		Type:         TemplateHeadless,
		AudienceCondition: map[string]any{
			"logic":  "AND",
			"groups": []any{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "camp1" {
		t.Errorf("id = %s, want camp1", resp.ID)
	}
	if resp.Status != CampaignDraft {
		t.Errorf("status = %s, want DRAFT", resp.Status)
	}
}

func TestListCampaigns(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/campaigns" {
			t.Errorf("path = %s, want /campaigns", r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %s, want 2", got)
		}
		if got := r.URL.Query().Get("pageSize"); got != "5" {
			t.Errorf("pageSize = %s, want 5", got)
		}
		if got := r.URL.Query().Get("status"); got != "SENT" {
			t.Errorf("status = %s, want SENT", got)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []any{
				map[string]any{
					"id":          "camp1",
					"name":        "Launch",
					"subject":     "We're live!",
					"type":        "ALL",
					"status":      "SENT",
					"scheduledAt": nil,
				},
			},
			"total":      6,
			"page":       2,
			"pageSize":   5,
			"totalPages": 2,
		})
	})

	resp, err := c.ListCampaigns(context.Background(), &ListCampaignsRequest{
		Page:     2,
		PageSize: 5,
		Status:   CampaignSent,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Campaigns) != 1 {
		t.Fatalf("len(campaigns) = %d, want 1", len(resp.Campaigns))
	}
	if resp.Campaigns[0].Status != CampaignSent {
		t.Errorf("status = %s, want SENT", resp.Campaigns[0].Status)
	}
	if resp.Total != 6 {
		t.Errorf("total = %d, want 6", resp.Total)
	}
}

func TestSendCampaign(t *testing.T) {
	t.Run("immediate", func(t *testing.T) {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}
			if r.URL.Path != "/campaigns/camp1/send" {
				t.Errorf("path = %s, want /campaigns/camp1/send", r.URL.Path)
			}

			body, _ := io.ReadAll(r.Body)
			var req map[string]any
			json.Unmarshal(body, &req)
			if req["scheduledFor"] != nil {
				t.Errorf("scheduledFor = %v, want nil", req["scheduledFor"])
			}

			w.WriteHeader(http.StatusOK)
		})

		err := c.SendCampaign(context.Background(), "camp1", &SendCampaignRequest{})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("scheduled", func(t *testing.T) {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			var req map[string]any
			json.Unmarshal(body, &req)
			if req["scheduledFor"] != "2025-06-01T10:00:00Z" {
				t.Errorf("scheduledFor = %v, want 2025-06-01T10:00:00Z", req["scheduledFor"])
			}

			w.WriteHeader(http.StatusOK)
		})

		scheduled := "2025-06-01T10:00:00Z"
		err := c.SendCampaign(context.Background(), "camp1", &SendCampaignRequest{
			ScheduledFor: &scheduled,
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}
