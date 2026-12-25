package plunk

import (
	"context"
	"net/http"
)

// Send status constants.
const (
	SendQueued    = "queued"    // The email is on its way.
	SendScheduled = "scheduled" // The email is held until its scheduled time.
	SendThrottled = "throttled" // The email was held back by the throttle, and nothing was sent.
)

// Attachment disposition constants.
const (
	DispositionAttachment = "attachment" // A downloadable file.
	DispositionInline     = "inline"     // An image embedded in the body.
)

// Throttle scope constants.
const (
	ThrottleRecipient = "recipient" // Each recipient is throttled separately.
	ThrottleProject   = "project"   // The whole project is throttled, whoever the recipient is.
)

// SendRequest is the request for [Client.Send].
type SendRequest struct {
	// IdempotencyKey identifies the operation, so that Plunk performs it at most
	// once. It covers the request as a whole, not each recipient. See
	// [ErrIdempotencyKeyReused].
	IdempotencyKey string

	To []Address

	// From is the sender. It can be left empty if the template has a sender.
	From Address

	Subject  string
	Body     string
	Template string
	Name     string

	// Subscribed sets the subscription state of the recipients. If nil, existing
	// contacts keep their state, and new contacts are not subscribed.
	Subscribed *bool

	Data        map[string]any
	Headers     map[string]string
	Reply       string
	Attachments []Attachment
	Delivery    *Delivery
}

// Delivery configures when, and whether, an email is sent.
type Delivery struct {
	// At is the time to send the email, as an ISO 8601 timestamp with a timezone.
	// It can be at most 30 days ahead. If it is empty or not in the future, the
	// email is sent immediately.
	At string `json:"at,omitempty"`

	// Throttle limits how often a recipient gets the email. If nil, the email is
	// not throttled.
	Throttle *Throttle `json:"throttle,omitempty"`
}

// Throttle limits a notification to one email per window. A notification is
// identified by the template and Key. The zero value sends a templated
// notification to each recipient once, ever.
type Throttle struct {
	// Window is the length of the window in minutes, hours or days, such as
	// "30m", "24h" or "7d". It can be from 1 minute to 365 days. If empty, the
	// notification is sent only once, ever.
	Window string `json:"window,omitempty"`

	// Key tells apart notifications that use the same template. It is required
	// when sending without a template.
	Key string `json:"key,omitempty"`

	// Scope is one of the Throttle* constants. Plunk defaults to
	// [ThrottleRecipient].
	Scope string `json:"scope,omitempty"`
}

// Attachment represents a file attachment for a transactional email. Content
// must be base64-encoded. A maximum of 10 attachments totaling 10 MB is
// allowed per request.
type Attachment struct {
	Filename    string `json:"filename"`
	Content     string `json:"content"`
	ContentType string `json:"contentType"`

	// Disposition is one of the Disposition* constants. Plunk defaults to
	// [DispositionAttachment].
	Disposition string `json:"disposition,omitempty"`

	// ContentID identifies an inline image, so that the body can reference it as
	// <img src="cid:...">. It is required for [DispositionInline].
	ContentID string `json:"contentId,omitempty"`
}

// SendResponse is the response from [Client.Send].
type SendResponse struct {
	Emails    []SendEmail `json:"emails"`
	Timestamp string      `json:"timestamp"`
}

// SendEmail represents the outcome for a single recipient in the response.
type SendEmail struct {
	Contact SendContact `json:"contact"`

	// Email is the ID of the email. It is empty if the email was throttled.
	Email string `json:"email"`

	// Status is one of the Send* constants.
	Status string `json:"status"`

	// ScheduledFor is when a scheduled email will be sent.
	ScheduledFor *string `json:"scheduledFor"`

	// NextAllowedAt is when a throttled email may be sent to the recipient again.
	// It is nil if the email was not throttled, or may never be sent again.
	NextAllowedAt *string `json:"nextAllowedAt"`
}

// SendContact represents a contact associated with a sent email.
type SendContact struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type sendRequest struct {
	To          toField           `json:"to"`
	From        *Address          `json:"from,omitempty"`
	Subject     string            `json:"subject,omitempty"`
	Body        string            `json:"body,omitempty"`
	Template    string            `json:"template,omitempty"`
	Name        string            `json:"name,omitempty"`
	Subscribed  *bool             `json:"subscribed,omitempty"`
	Data        map[string]any    `json:"data,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Reply       string            `json:"reply,omitempty"`
	Attachments []Attachment      `json:"attachments,omitempty"`
	Delivery    *Delivery         `json:"delivery,omitempty"`
}

// Send sends or schedules a transactional email. It requires a secret API key.
//
// A throttled email is not an error. Check the Status of each email in the
// response to tell whether it was sent.
func (c *Client) Send(ctx context.Context, req *SendRequest) (*SendResponse, error) {
	jr := sendRequest{
		To:          toField(req.To),
		Subject:     req.Subject,
		Body:        req.Body,
		Template:    req.Template,
		Name:        req.Name,
		Subscribed:  req.Subscribed,
		Data:        req.Data,
		Headers:     req.Headers,
		Reply:       req.Reply,
		Attachments: req.Attachments,
		Delivery:    req.Delivery,
	}
	if req.From != (Address{}) {
		jr.From = &req.From
	}

	var resp struct {
		Success bool         `json:"success"`
		Data    SendResponse `json:"data"`
	}
	if err := c.doWithKeys(ctx, c.APIKey, req.IdempotencyKey, http.MethodPost, "/v1/send", jr, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
