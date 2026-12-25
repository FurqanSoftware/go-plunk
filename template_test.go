package plunk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func TestCreateTemplate(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/templates" {
			t.Errorf("path = %s, want /templates", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		want := map[string]any{
			"name":        "Welcome",
			"description": "Sent on signup",
			"subject":     "Welcome!",
			"body":        "<h1>Hi</h1>",
			"from":        "hello@acme.com",
			"fromName":    "Acme",
			"replyTo":     "support@acme.com",
			"type":        "TRANSACTIONAL",
		}
		if !reflect.DeepEqual(req, want) {
			t.Errorf("request = %v, want %v", req, want)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{
			"id": "t1",
			"name": "Welcome",
			"description": "Sent on signup",
			"subject": "Welcome!",
			"body": "<h1>Hi</h1>",
			"from": "hello@acme.com",
			"fromName": "Acme",
			"replyTo": "support@acme.com",
			"type": "TRANSACTIONAL",
			"projectId": "p1",
			"createdAt": "2025-01-01T00:00:00Z",
			"updatedAt": "2025-01-02T00:00:00Z"
		}`)
	})

	resp, err := c.CreateTemplate(context.Background(), &CreateTemplateRequest{
		Name:        "Welcome",
		Description: "Sent on signup",
		Subject:     "Welcome!",
		Body:        "<h1>Hi</h1>",
		From:        "hello@acme.com",
		FromName:    "Acme",
		ReplyTo:     "support@acme.com",
		Type:        TemplateTransactional,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := &Template{
		ID:          "t1",
		Name:        "Welcome",
		Description: "Sent on signup",
		Subject:     "Welcome!",
		Body:        "<h1>Hi</h1>",
		From:        "hello@acme.com",
		FromName:    "Acme",
		ReplyTo:     "support@acme.com",
		Type:        TemplateTransactional,
		CreatedAt:   "2025-01-01T00:00:00Z",
		UpdatedAt:   "2025-01-02T00:00:00Z",
	}
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("template = %+v, want %+v", resp, want)
	}
}

func TestCreateTemplateOmitsOptionalFields(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		json.NewDecoder(r.Body).Decode(&req)
		for _, k := range []string{"type", "description", "fromName", "replyTo"} {
			if v, ok := req[k]; ok {
				t.Errorf("%s = %q, want it omitted", k, v)
			}
		}
		w.WriteHeader(http.StatusCreated)
		io.WriteString(w, `{"id": "t1"}`)
	})

	_, err := c.CreateTemplate(context.Background(), &CreateTemplateRequest{
		Name:    "Welcome",
		Subject: "Welcome!",
		Body:    "<h1>Hi</h1>",
		From:    "hello@acme.com",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestListTemplates(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/templates" {
			t.Errorf("path = %s, want /templates", r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %s, want 2", got)
		}
		if got := r.URL.Query().Get("pageSize"); got != "5" {
			t.Errorf("pageSize = %s, want 5", got)
		}
		if got := r.URL.Query().Get("type"); got != "MARKETING" {
			t.Errorf("type = %s, want MARKETING", got)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"data": []any{
				map[string]any{
					"id":        "t1",
					"name":      "Promo",
					"subject":   "Sale!",
					"body":      "<p>50% off</p>",
					"type":      "MARKETING",
					"createdAt": "2025-01-01T00:00:00Z",
				},
			},
			"total":      10,
			"page":       2,
			"pageSize":   5,
			"totalPages": 2,
		})
	})

	resp, err := c.ListTemplates(context.Background(), &ListTemplatesRequest{
		Page:     2,
		PageSize: 5,
		Type:     TemplateMarketing,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Templates) != 1 {
		t.Fatalf("len(templates) = %d, want 1", len(resp.Templates))
	}
	if resp.Templates[0].ID != "t1" {
		t.Errorf("templates[0].id = %s, want t1", resp.Templates[0].ID)
	}
	if resp.Total != 10 {
		t.Errorf("total = %d, want 10", resp.Total)
	}
	if resp.TotalPages != 2 {
		t.Errorf("totalPages = %d, want 2", resp.TotalPages)
	}
}
