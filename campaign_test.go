package plunk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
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
		wantCond := map[string]any{
			"logic": "AND",
			"groups": []any{
				map[string]any{"filters": []any{
					map[string]any{"field": "data.plan", "operator": "equals", "value": "premium"},
				}},
			},
		}
		if !reflect.DeepEqual(req["audienceCondition"], wantCond) {
			t.Errorf("audienceCondition = %v, want %v", req["audienceCondition"], wantCond)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"id":           "camp1",
				"name":         "Launch",
				"subject":      "We're live!",
				"type":         "HEADLESS",
				"status":       "DRAFT",
				"scheduledFor": nil,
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
		AudienceCondition: &FilterCondition{
			Logic: LogicAnd,
			Groups: []FilterGroup{
				{Filters: []Filter{{Field: "data.plan", Operator: OpEquals, Value: "premium"}}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != "camp1" {
		t.Errorf("id = %s, want camp1", resp.ID)
	}
	if resp.ScheduledFor != nil {
		t.Errorf("scheduledFor = %s, want nil", *resp.ScheduledFor)
	}
	if resp.Status != CampaignDraft {
		t.Errorf("status = %s, want DRAFT", resp.Status)
	}
}

func TestCampaignUnmarshal(t *testing.T) {
	var got Campaign
	err := json.Unmarshal([]byte(`{
		"id": "camp1",
		"name": "Launch",
		"description": "Launch announcement",
		"subject": "We're live!",
		"body": "<h1>Hello</h1>",
		"from": "hello@acme.com",
		"fromName": "Acme",
		"replyTo": "support@acme.com",
		"type": "MARKETING",
		"status": "CANCELLED",
		"audienceType": "FILTERED",
		"audienceCondition": {"logic": "OR", "groups": [{"filters": [{"field": "data.plan", "operator": "exists"}]}]},
		"segmentId": "seg1",
		"scheduledFor": "2025-06-01T10:00:00Z",
		"totalRecipients": 6,
		"sentCount": 5,
		"deliveredCount": 4,
		"openedCount": 3,
		"clickedCount": 2,
		"bouncedCount": 1,
		"projectId": "p1",
		"sentAt": "2025-06-01T10:00:05Z",
		"createdAt": "2025-01-01T00:00:00Z",
		"updatedAt": "2025-01-02T00:00:00Z"
	}`), &got)
	if err != nil {
		t.Fatal(err)
	}

	scheduledFor, sentAt := "2025-06-01T10:00:00Z", "2025-06-01T10:00:05Z"
	want := Campaign{
		ID:           "camp1",
		Name:         "Launch",
		Description:  "Launch announcement",
		Subject:      "We're live!",
		Body:         "<h1>Hello</h1>",
		From:         "hello@acme.com",
		FromName:     "Acme",
		ReplyTo:      "support@acme.com",
		Type:         TemplateMarketing,
		Status:       CampaignCancelled,
		AudienceType: AudienceFiltered,
		AudienceCondition: &FilterCondition{
			Logic:  LogicOr,
			Groups: []FilterGroup{{Filters: []Filter{{Field: "data.plan", Operator: OpExists}}}},
		},
		SegmentID:       "seg1",
		TotalRecipients: 6,
		SentCount:       5,
		DeliveredCount:  4,
		OpenedCount:     3,
		ClickedCount:    2,
		BouncedCount:    1,
		ScheduledFor:    &scheduledFor,
		SentAt:          &sentAt,
		CreatedAt:       "2025-01-01T00:00:00Z",
		UpdatedAt:       "2025-01-02T00:00:00Z",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("campaign = %+v, want %+v", got, want)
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
					"id":           "camp1",
					"name":         "Launch",
					"subject":      "We're live!",
					"type":         "MARKETING",
					"status":       "SENT",
					"scheduledFor": nil,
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
