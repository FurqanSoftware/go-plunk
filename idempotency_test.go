package plunk

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestIdempotencyKey(t *testing.T) {
	send := func(c *Client, key string) error {
		_, err := c.Send(context.Background(), &SendRequest{
			IdempotencyKey: key,
			To:             []Address{Addr("user@example.com")},
			From:           Addr("hello@acme.com"),
			Subject:        "Hello",
			Body:           "<p>Hi</p>",
		})
		return err
	}
	track := func(c *Client, key string) error {
		_, err := c.Track(context.Background(), &TrackRequest{
			IdempotencyKey: key,
			Email:          "user@example.com",
			Event:          "signup",
		})
		return err
	}

	tests := []struct {
		name string
		call func(*Client, string) error
		key  string
		want []string
	}{
		{"send", send, "order-1", []string{"order-1"}},
		{"send without key", send, "", nil},
		{"track", track, "order-1", []string{"order-1"}},
		{"track without key", track, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				got := r.Header.Values("Idempotency-Key")
				if strings.Join(got, ",") != strings.Join(tt.want, ",") || len(got) != len(tt.want) {
					t.Errorf("Idempotency-Key = %q, want %q", got, tt.want)
				}
				body, _ := io.ReadAll(r.Body)
				if strings.Contains(strings.ToLower(string(body)), "idempotency") {
					t.Errorf("body = %s, want no idempotency key", body)
				}
				io.WriteString(w, `{"success":true,"data":{}}`)
			})
			if err := tt.call(c, tt.key); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestIdempotencyKeyReusedOnRetry(t *testing.T) {
	var keys []string
	c := retryTestClient(t, fastRetry(3), func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if len(keys) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusConflict)
		io.WriteString(w, `{
			"success": false,
			"error": {
				"code": "IDEMPOTENCY_KEY_REUSED",
				"message": "Idempotency-Key \"order-1\" has already been used",
				"statusCode": 409,
				"details": {"key": "order-1", "originalStatusCode": 200}
			}
		}`)
	})

	_, err := c.Track(context.Background(), &TrackRequest{
		IdempotencyKey: "order-1",
		Email:          "user@example.com",
		Event:          "signup",
	})
	if !errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("err = %v, want ErrIdempotencyKeyReused", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	if details, _ := apiErr.Details.(map[string]any); details["originalStatusCode"] != 200.0 {
		t.Errorf("details = %v, want originalStatusCode 200", apiErr.Details)
	}
	if got := strings.Join(keys, ","); got != "order-1,order-1" {
		t.Errorf("keys = %s, want the same key on both attempts", got)
	}
}

func TestOtherConflictIsNotIdempotencyKeyReused(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		io.WriteString(w, `{"success":false,"error":{"code":"CONFLICT","message":"Conflict"}}`)
	})

	_, err := c.UpdateContact(context.Background(), "c1", &UpdateContactRequest{})
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Is(err, ErrIdempotencyKeyReused) {
		t.Errorf("err = %v matches ErrIdempotencyKeyReused", err)
	}
}
