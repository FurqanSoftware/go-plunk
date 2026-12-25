package plunk

import (
	"context"
	"net/http"
)

// TrackRequest is the request for [Client.Track]. Subscribed defaults to true
// on the server when nil.
type TrackRequest struct {
	// IdempotencyKey identifies the operation, so that Plunk performs it at most
	// once. See [ErrIdempotencyKeyReused].
	IdempotencyKey string `json:"-"`

	Email      string         `json:"email"`
	Event      string         `json:"event"`
	Subscribed *bool          `json:"subscribed,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}

// TrackResponse is the response from [Client.Track].
type TrackResponse struct {
	Contact   string `json:"contact"`
	Event     string `json:"event"`
	Timestamp string `json:"timestamp"`
}

// Track tracks an event for a contact. It requires a public API key, which is
// taken from PublicKey, or from APIKey if PublicKey is empty.
func (c *Client) Track(ctx context.Context, req *TrackRequest) (*TrackResponse, error) {
	var resp struct {
		Success bool          `json:"success"`
		Data    TrackResponse `json:"data"`
	}
	key := c.PublicKey
	if key == "" {
		key = c.APIKey
	}
	if err := c.doWithKeys(ctx, key, req.IdempotencyKey, http.MethodPost, "/v1/track", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
