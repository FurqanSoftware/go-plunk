package plunk

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// Template type constants.
const (
	TemplateTransactional = "TRANSACTIONAL"
	TemplateMarketing     = "MARKETING"
	TemplateHeadless      = "HEADLESS" // Sent without Plunk's footer and unsubscribe headers.
)

// Template represents a Plunk email template.
type Template struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Subject     string `json:"subject"`
	Body        string `json:"body"`
	From        string `json:"from"`
	FromName    string `json:"fromName"`
	ReplyTo     string `json:"replyTo"`
	Type        string `json:"type"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// CreateTemplateRequest is the request for [Client.CreateTemplate]. The domain
// of From must be verified for the project.
type CreateTemplateRequest struct {
	Name        string `json:"name"`
	Subject     string `json:"subject"`
	Body        string `json:"body"`
	From        string `json:"from"`
	Type        string `json:"type,omitempty"` // One of the Template* constants; Plunk defaults to TemplateMarketing.
	Description string `json:"description,omitempty"`
	FromName    string `json:"fromName,omitempty"`
	ReplyTo     string `json:"replyTo,omitempty"`
}

// CreateTemplate creates a new email template. It requires a secret API key.
func (c *Client) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*Template, error) {
	var resp Template
	if err := c.do(ctx, http.MethodPost, "/templates", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListTemplatesRequest is the request for [Client.ListTemplates]. Page is 1-based.
type ListTemplatesRequest struct {
	Page     int
	PageSize int
	Type     string
	Search   string
}

// ListTemplatesResponse is the response from [Client.ListTemplates].
type ListTemplatesResponse struct {
	Templates  []Template `json:"data"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"pageSize"`
	TotalPages int        `json:"totalPages"`
}

// ListTemplates retrieves a paginated list of templates. It requires a secret
// API key.
func (c *Client) ListTemplates(ctx context.Context, req *ListTemplatesRequest) (*ListTemplatesResponse, error) {
	q := url.Values{}
	if req != nil {
		if req.Page > 0 {
			q.Set("page", strconv.Itoa(req.Page))
		}
		if req.PageSize > 0 {
			q.Set("pageSize", strconv.Itoa(req.PageSize))
		}
		if req.Type != "" {
			q.Set("type", req.Type)
		}
		if req.Search != "" {
			q.Set("search", req.Search)
		}
	}

	path := "/templates"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}

	var resp ListTemplatesResponse
	if err := c.do(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
