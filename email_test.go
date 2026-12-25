package plunk

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func TestEmails(t *testing.T) {
	tests := []struct {
		name       string
		call       func(*Client) (*Email, error)
		wantMethod string
		wantPath   string
		wantBody   string
	}{
		{
			name:       "get",
			call:       func(c *Client) (*Email, error) { return c.GetEmail(context.Background(), "e1") },
			wantMethod: http.MethodGet,
			wantPath:   "/emails/e1",
		},
		{
			name: "reschedule",
			call: func(c *Client) (*Email, error) {
				return c.RescheduleEmail(context.Background(), "e1", &RescheduleEmailRequest{At: "2026-11-02T09:00:00Z"})
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/emails/e1",
			wantBody:   `{"delivery":{"at":"2026-11-02T09:00:00Z"}}`,
		},
		{
			name:       "cancel",
			call:       func(c *Client) (*Email, error) { return c.CancelEmail(context.Background(), "e1") },
			wantMethod: http.MethodPost,
			wantPath:   "/emails/e1/cancel",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.wantMethod {
					t.Errorf("method = %s, want %s", r.Method, tt.wantMethod)
				}
				if r.URL.Path != tt.wantPath {
					t.Errorf("path = %s, want %s", r.URL.Path, tt.wantPath)
				}
				if body, _ := io.ReadAll(r.Body); string(body) != tt.wantBody {
					t.Errorf("body = %s, want %s", body, tt.wantBody)
				}
				io.WriteString(w, `{
					"id": "e1",
					"status": "SCHEDULED",
					"sourceType": "TRANSACTIONAL",
					"subject": "Your trial ends in 3 days",
					"contact": {"id": "c1", "email": "user@example.com"},
					"scheduledFor": "2026-11-02T09:00:00.000Z",
					"sentAt": null,
					"createdAt": "2026-10-25T10:30:00.000Z"
				}`)
			})

			got, err := tt.call(c)
			if err != nil {
				t.Fatal(err)
			}
			scheduledFor := "2026-11-02T09:00:00.000Z"
			want := &Email{
				ID:           "e1",
				Status:       EmailScheduled,
				SourceType:   SourceTransactional,
				Subject:      "Your trial ends in 3 days",
				Contact:      SendContact{ID: "c1", Email: "user@example.com"},
				ScheduledFor: &scheduledFor,
				CreatedAt:    "2026-10-25T10:30:00.000Z",
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("email = %+v, want %+v", got, want)
			}
		})
	}
}
