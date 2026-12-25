package plunk

import (
	"context"
	"net/http"
)

// Email status constants.
const (
	EmailScheduled  = "SCHEDULED"
	EmailCancelled  = "CANCELLED"
	EmailPending    = "PENDING"
	EmailSending    = "SENDING"
	EmailSent       = "SENT"
	EmailDelivered  = "DELIVERED"
	EmailOpened     = "OPENED"
	EmailClicked    = "CLICKED"
	EmailBounced    = "BOUNCED"
	EmailComplained = "COMPLAINED"
	EmailFailed     = "FAILED"
)

// Email source type constants.
const (
	SourceTransactional = "TRANSACTIONAL"
	SourceCampaign      = "CAMPAIGN"
	SourceWorkflow      = "WORKFLOW"
	SourceInbound       = "INBOUND"
)

// Email represents a Plunk email.
type Email struct {
	ID           string      `json:"id"`
	Status       string      `json:"status"`     // One of the Email* constants.
	SourceType   string      `json:"sourceType"` // One of the Source* constants.
	Subject      string      `json:"subject"`
	Contact      SendContact `json:"contact"`
	ScheduledFor *string     `json:"scheduledFor"` // Nil if the email was not scheduled.
	SentAt       *string     `json:"sentAt"`       // Nil if the email has not been sent.
	CreatedAt    string      `json:"createdAt"`
}

// GetEmail retrieves an email by ID, as returned by [Client.Send]. It requires a
// secret API key.
func (c *Client) GetEmail(ctx context.Context, id string) (*Email, error) {
	var resp Email
	if err := c.do(ctx, http.MethodGet, "/emails/"+id, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RescheduleEmailRequest is the request for [Client.RescheduleEmail].
type RescheduleEmailRequest struct {
	// At is the new time to send the email, as an ISO 8601 timestamp with a
	// timezone. It can be at most 30 days ahead. If it is not in the future, the
	// email is sent immediately.
	At string
}

// RescheduleEmail moves a scheduled email to another time. It requires a secret
// API key.
//
// It fails with an [Error] with the code "EMAIL_NOT_SCHEDULED" if the email is
// already sending, sent or cancelled.
func (c *Client) RescheduleEmail(ctx context.Context, id string, req *RescheduleEmailRequest) (*Email, error) {
	var body struct {
		Delivery struct {
			At string `json:"at"`
		} `json:"delivery"`
	}
	body.Delivery.At = req.At

	var resp Email
	if err := c.do(ctx, http.MethodPatch, "/emails/"+id, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CancelEmail permanently cancels a scheduled email. It requires a secret API
// key.
//
// It fails with an [Error] with the code "EMAIL_NOT_SCHEDULED" if the email is
// already sending, sent or cancelled.
func (c *Client) CancelEmail(ctx context.Context, id string) (*Email, error) {
	var resp Email
	if err := c.do(ctx, http.MethodPost, "/emails/"+id+"/cancel", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
