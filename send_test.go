package plunk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func TestSendOptionalFields(t *testing.T) {
	yes, no := true, false
	tests := []struct {
		name string
		req  *SendRequest
		want string
	}{
		{
			"unset",
			&SendRequest{To: []Address{Addr("user@example.com")}, Template: "t1"},
			`{"to":"user@example.com","template":"t1"}`,
		},
		{
			"sender without name",
			&SendRequest{To: []Address{Addr("user@example.com")}, From: Addr("hello@acme.com"), Template: "t1"},
			`{"to":"user@example.com","from":"hello@acme.com","template":"t1"}`,
		},
		{
			"sender with name",
			&SendRequest{To: []Address{Addr("user@example.com")}, From: Address{Name: "Acme", Email: "hello@acme.com"}, Template: "t1"},
			`{"to":"user@example.com","from":{"name":"Acme","email":"hello@acme.com"},"template":"t1"}`,
		},
		{
			"subscribed",
			&SendRequest{To: []Address{Addr("user@example.com")}, Template: "t1", Subscribed: &yes},
			`{"to":"user@example.com","template":"t1","subscribed":true}`,
		},
		{
			"unsubscribed",
			&SendRequest{To: []Address{Addr("user@example.com")}, Template: "t1", Subscribed: &no},
			`{"to":"user@example.com","template":"t1","subscribed":false}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if body, _ := io.ReadAll(r.Body); string(body) != tt.want {
					t.Errorf("body = %s, want %s", body, tt.want)
				}
				io.WriteString(w, `{"success":true,"data":{"emails":[]}}`)
			})
			if _, err := c.Send(context.Background(), tt.req); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSendDelivery(t *testing.T) {
	tests := []struct {
		name     string
		delivery *Delivery
		want     string
	}{
		{"none", nil, ""},
		{"scheduled", &Delivery{At: "2026-11-01T09:00:00Z"}, `{"at":"2026-11-01T09:00:00Z"}`},
		{"throttled once ever", &Delivery{Throttle: &Throttle{}}, `{"throttle":{}}`},
		{
			"scheduled and throttled",
			&Delivery{
				At:       "2026-11-01T09:00:00Z",
				Throttle: &Throttle{Window: "24h", Key: "org_123", Scope: ThrottleProject},
			},
			`{"at":"2026-11-01T09:00:00Z","throttle":{"window":"24h","key":"org_123","scope":"project"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					Delivery json.RawMessage `json:"delivery"`
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				if got := string(req.Delivery); got != tt.want {
					t.Errorf("delivery = %s, want %s", got, tt.want)
				}
				io.WriteString(w, `{"success":true,"data":{"emails":[]}}`)
			})

			_, err := c.Send(context.Background(), &SendRequest{
				To:       []Address{Addr("user@example.com")},
				From:     Addr("hello@acme.com"),
				Template: "t1",
				Delivery: tt.delivery,
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSendAttachments(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		want := []any{
			map[string]any{
				"filename":    "invoice.pdf",
				"content":     "cGRm",
				"contentType": "application/pdf",
			},
			map[string]any{
				"filename":    "logo.png",
				"content":     "cG5n",
				"contentType": "image/png",
				"disposition": "inline",
				"contentId":   "logo",
			},
		}
		if !reflect.DeepEqual(req["attachments"], want) {
			t.Errorf("attachments = %v, want %v", req["attachments"], want)
		}
		io.WriteString(w, `{"success":true,"data":{"emails":[]}}`)
	})

	_, err := c.Send(context.Background(), &SendRequest{
		To:      []Address{Addr("user@example.com")},
		From:    Addr("hello@acme.com"),
		Subject: "Hello",
		Body:    `<img src="cid:logo">`,
		Attachments: []Attachment{
			{Filename: "invoice.pdf", Content: "cGRm", ContentType: "application/pdf"},
			{
				Filename:    "logo.png",
				Content:     "cG5n",
				ContentType: "image/png",
				Disposition: DispositionInline,
				ContentID:   "logo",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSendStatuses(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{
			"success": true,
			"data": {
				"emails": [
					{"contact": {"id": "c1", "email": "a@example.com"}, "email": "e1", "status": "queued"},
					{"contact": {"id": "c2", "email": "b@example.com"}, "email": "e2", "status": "scheduled", "scheduledFor": "2026-11-01T09:00:00.000Z"},
					{"contact": {"id": "c3", "email": "c@example.com"}, "email": null, "status": "throttled", "nextAllowedAt": "2026-10-26T09:41:02.000Z"},
					{"contact": {"id": "c4", "email": "d@example.com"}, "email": null, "status": "throttled", "nextAllowedAt": null}
				],
				"timestamp": "2026-10-25T14:03:11.000Z"
			}
		}`)
	})

	resp, err := c.Send(context.Background(), &SendRequest{})
	if err != nil {
		t.Fatal(err)
	}
	scheduledFor, nextAllowedAt := "2026-11-01T09:00:00.000Z", "2026-10-26T09:41:02.000Z"
	want := []SendEmail{
		{Contact: SendContact{ID: "c1", Email: "a@example.com"}, Email: "e1", Status: SendQueued},
		{Contact: SendContact{ID: "c2", Email: "b@example.com"}, Email: "e2", Status: SendScheduled, ScheduledFor: &scheduledFor},
		{Contact: SendContact{ID: "c3", Email: "c@example.com"}, Status: SendThrottled, NextAllowedAt: &nextAllowedAt},
		{Contact: SendContact{ID: "c4", Email: "d@example.com"}, Status: SendThrottled},
	}
	if !reflect.DeepEqual(resp.Emails, want) {
		t.Errorf("emails = %+v, want %+v", resp.Emails, want)
	}
}
