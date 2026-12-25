package plunk

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New("sk_test", WithBaseURL(srv.URL))
}

func TestSend(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/v1/send" {
			t.Errorf("path = %s, want /v1/send", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk_test" {
			t.Errorf("authorization = %s, want Bearer sk_test", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("content-type = %s, want application/json", got)
		}

		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if req["to"] != "user@example.com" {
			t.Errorf("to = %v, want user@example.com", req["to"])
		}
		if req["subject"] != "Hello" {
			t.Errorf("subject = %v, want Hello", req["subject"])
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"emails": []any{
					map[string]any{
						"contact": map[string]any{"id": "c1", "email": "user@example.com"},
						"email":   "e1",
					},
				},
				"timestamp": "2025-01-01T00:00:00Z",
			},
		})
	})

	resp, err := c.Send(context.Background(), &SendRequest{
		To:      []Address{Addr("user@example.com")},
		From:    Address{Name: "Acme", Email: "hello@acme.com"},
		Subject: "Hello",
		Body:    "<p>Hi</p>",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Emails) != 1 {
		t.Fatalf("len(emails) = %d, want 1", len(resp.Emails))
	}
	if resp.Emails[0].Contact.ID != "c1" {
		t.Errorf("contact id = %s, want c1", resp.Emails[0].Contact.ID)
	}
	if resp.Timestamp != "2025-01-01T00:00:00Z" {
		t.Errorf("timestamp = %s, want 2025-01-01T00:00:00Z", resp.Timestamp)
	}
}

func TestTrack(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/track" {
			t.Errorf("path = %s, want /v1/track", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		json.Unmarshal(body, &req)
		if req["email"] != "user@example.com" {
			t.Errorf("email = %v, want user@example.com", req["email"])
		}
		if req["event"] != "signup" {
			t.Errorf("event = %v, want signup", req["event"])
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"contact":   "c1",
				"event":     "ev1",
				"timestamp": "2025-01-01T00:00:00Z",
			},
		})
	})

	resp, err := c.Track(context.Background(), &TrackRequest{
		Email: "user@example.com",
		Event: "signup",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Contact != "c1" {
		t.Errorf("contact = %s, want c1", resp.Contact)
	}
	if resp.Event != "ev1" {
		t.Errorf("event = %s, want ev1", resp.Event)
	}
}

func TestAPIKeySelection(t *testing.T) {
	track := func(c *Client) error {
		_, err := c.Track(context.Background(), &TrackRequest{Email: "user@example.com", Event: "signup"})
		return err
	}
	verify := func(c *Client) error {
		_, err := c.Verify(context.Background(), &VerifyRequest{Email: "user@example.com"})
		return err
	}

	tests := []struct {
		name   string
		apiKey string
		opts   []Option
		call   func(*Client) error
		want   string
	}{
		{"track uses public key", "sk_test", []Option{WithPublicKey("pk_test")}, track, "Bearer pk_test"},
		{"track falls back to API key", "pk_test", nil, track, "Bearer pk_test"},
		{"other methods use API key", "sk_test", []Option{WithPublicKey("pk_test")}, verify, "Bearer sk_test"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("Authorization")
				w.Write([]byte(`{"success":true,"data":{}}`))
			}))
			defer srv.Close()

			c := New(tt.apiKey, append(tt.opts, WithBaseURL(srv.URL))...)
			if err := tt.call(c); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("authorization = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestVerify(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/verify" {
			t.Errorf("path = %s, want /v1/verify", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"email":           "user@example.com",
				"valid":           true,
				"isDisposable":    false,
				"isAlias":         false,
				"isTypo":          false,
				"isPlusAddressed": false,
				"isPersonalEmail": true,
				"domainExists":    true,
				"hasWebsite":      true,
				"hasMxRecords":    true,
				"reasons":        []string{"Email appears to be valid"},
			},
		})
	})

	resp, err := c.Verify(context.Background(), &VerifyRequest{
		Email: "user@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Valid {
		t.Error("valid = false, want true")
	}
	if !resp.IsPersonalEmail {
		t.Error("isPersonalEmail = false, want true")
	}
	if len(resp.Reasons) != 1 {
		t.Fatalf("len(reasons) = %d, want 1", len(resp.Reasons))
	}
}

func TestVerifyTypo(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"success":true,"data":{"email":"user@gmial.com","isTypo":true,"suggestedEmail":"user@gmail.com"}}`)
	})

	resp, err := c.Verify(context.Background(), &VerifyRequest{Email: "user@gmial.com"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.SuggestedEmail != "user@gmail.com" {
		t.Errorf("suggestedEmail = %s, want user@gmail.com", resp.SuggestedEmail)
	}
}

func TestAPIError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		io.WriteString(w, `{
			"success": false,
			"error": {
				"code": "VALIDATION_ERROR",
				"message": "Request validation failed",
				"statusCode": 422,
				"requestId": "abc-123",
				"errors": [
					{"field": "email", "message": "Invalid email address", "code": "invalid_format"}
				],
				"details": {"resource": "Contact"},
				"suggestion": "Check the email."
			},
			"timestamp": "2025-11-30T10:30:00.000Z"
		}`)
	})

	_, err := c.Track(context.Background(), &TrackRequest{Email: "user", Event: "signup"})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *Error, got %v", err)
	}
	want := &Error{
		StatusCode: 422,
		Code:       "VALIDATION_ERROR",
		Message:    "Request validation failed",
		RequestID:  "abc-123",
		Errors:     []FieldError{{Field: "email", Message: "Invalid email address", Code: "invalid_format"}},
		Details:    map[string]any{"resource": "Contact"},
		Suggestion: "Check the email.",
	}
	if !reflect.DeepEqual(apiErr, want) {
		t.Errorf("error = %+v, want %+v", apiErr, want)
	}
	if got, want := err.Error(), "plunk: Request validation failed (status 422, code VALIDATION_ERROR)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestAPIErrorUnknownFormat(t *testing.T) {
	for _, body := range []string{
		"<html>Forbidden</html>",
		`{"message":"Forbidden"}`,
		`{"error":"Forbidden"}`,
		"",
	} {
		t.Run(body, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				io.WriteString(w, body)
			})

			_, err := c.Track(context.Background(), &TrackRequest{Email: "user@example.com", Event: "signup"})
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *Error, got %v", err)
			}
			if apiErr.StatusCode != http.StatusForbidden {
				t.Errorf("status code = %d, want 403", apiErr.StatusCode)
			}
			if apiErr.Message != body {
				t.Errorf("message = %q, want %q", apiErr.Message, body)
			}
		})
	}
}
