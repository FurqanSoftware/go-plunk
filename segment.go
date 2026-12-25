package plunk

import (
	"context"
	"net/http"
)

// Segment type constants.
const (
	SegmentDynamic = "DYNAMIC" // Members are the contacts matching a condition.
	SegmentStatic  = "STATIC"  // Members are managed manually.
)

// Segment represents a Plunk segment. Condition is nil for static segments.
type Segment struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	Type            string           `json:"type"`
	Condition       *FilterCondition `json:"condition"`
	TrackMembership bool             `json:"trackMembership"`
	MemberCount     int              `json:"memberCount"`
	CreatedAt       string           `json:"createdAt"`
	UpdatedAt       string           `json:"updatedAt"`
}

// CreateSegmentRequest is the request for [Client.CreateSegment]. Condition is
// required for dynamic segments, and ignored for static ones.
type CreateSegmentRequest struct {
	Name            string           `json:"name"`
	Description     string           `json:"description,omitempty"`
	Type            string           `json:"type,omitempty"` // One of the Segment* constants; Plunk defaults to SegmentDynamic.
	Condition       *FilterCondition `json:"condition,omitempty"`
	TrackMembership bool             `json:"trackMembership,omitempty"`
}

// CreateSegment creates a new segment. It requires a secret API key.
func (c *Client) CreateSegment(ctx context.Context, req *CreateSegmentRequest) (*Segment, error) {
	var resp Segment
	if err := c.do(ctx, http.MethodPost, "/segments", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListSegments retrieves all segments. It requires a secret API key.
func (c *Client) ListSegments(ctx context.Context) ([]Segment, error) {
	var resp []Segment
	if err := c.do(ctx, http.MethodGet, "/segments", nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
