# go-plunk

Go client for the [Plunk](https://useplunk.com) API.

## Install

```sh
go get github.com/FurqanSoftware/go-plunk
```

## Usage

```go
import "github.com/FurqanSoftware/go-plunk"
```

### Create a Client

```go
client := plunk.New("sk_...")
```

Tracking events requires a public API key (`pk_...`), while everything else
requires a secret one (`sk_...`). Pass both to use them with the same client:

```go
client := plunk.New("sk_...", plunk.WithPublicKey("pk_..."))
```

If you only track events, `plunk.New("pk_...")` is enough.

Options can be passed to customize the client:

```go
client := plunk.New("sk_...",
    plunk.WithHTTPClient(customHTTPClient),
    plunk.WithBaseURL("https://custom-api.example.com"),
)
```

### Retries

Transient failures are retried automatically. By default a request is attempted
up to 3 times, with an exponential backoff starting at 500ms and capped at 30s,
jittered to spread out concurrent clients. A `Retry-After` header takes
precedence over the backoff; if it asks for a longer wait than the cap, the
request is not retried.

Network errors and the status codes 408, 429 and 5xx (other than 501) are
retried:

```go
client := plunk.New("sk_...", plunk.WithRetry(plunk.RetryConfig{
    MaxAttempts: 5,
    MinDelay:    time.Second,
    MaxDelay:    time.Minute,
}))

// Or turn retries off entirely.
client := plunk.New("sk_...", plunk.WithoutRetry())
```

Retries apply to non-idempotent requests such as `Send` as well. A request that
reached Plunk but whose response was lost in transit is retried, and the email
is sent twice. To prevent that, set an [idempotency key](#idempotency) on `Send`
and `Track` requests. For other methods, you can narrow the conditions with
`Retryable`:

```go
client := plunk.New("sk_...", plunk.WithRetry(plunk.RetryConfig{
    Retryable: func(req *http.Request, resp *http.Response, err error) bool {
        // Retry only when the server explicitly did not process the request.
        if req.Method == http.MethodPost {
            return err == nil && resp.StatusCode == http.StatusTooManyRequests
        }
        return plunk.DefaultRetryable(req, resp, err)
    },
}))
```

### Idempotency

Set `IdempotencyKey` on a `Send` or `Track` request to have Plunk perform it at
most once. Use a key that is unique to the operation:

```go
resp, err := client.Send(ctx, &plunk.SendRequest{
    IdempotencyKey: "receipt-order-1234",
    // ...
})
if errors.Is(err, plunk.ErrIdempotencyKeyReused) {
    // The key has already been used, and nothing was sent this time.
}
```

Plunk refuses a reused key instead of returning the original response, so you
can get this error from a single call: if the first attempt reached Plunk but
its response was lost, the automatic retry is refused.

It does not always mean that the email was sent, as Plunk also keeps the key
when the original request failed with a 5xx status. The `originalStatusCode` in
the error's `Details` tells these apart. Keys expire after 24 hours, and are
released if the request fails with a 4xx status.

### Send Transactional Email

```go
resp, err := client.Send(ctx, &plunk.SendRequest{
    To:      []plunk.Address{plunk.Addr("recipient@example.com")},
    From:    plunk.Address{Name: "Acme", Email: "hello@acme.com"},
    Subject: "Welcome!",
    Body:    "<h1>Hello</h1>",
})
```

To use a template, set `Template` instead of `Subject` and `Body`. `From` is
optional if the template has a sender:

```go
resp, err := client.Send(ctx, &plunk.SendRequest{
    To:       []plunk.Address{plunk.Addr("recipient@example.com")},
    Template: "template_id",
    Data:     map[string]any{"name": "Ana"},
})
```

Attachments are base64-encoded. To embed an image in the body, attach it inline
and reference its `ContentID`:

```go
resp, err := client.Send(ctx, &plunk.SendRequest{
    To:      []plunk.Address{plunk.Addr("recipient@example.com")},
    From:    plunk.Address{Name: "Acme", Email: "hello@acme.com"},
    Subject: "Welcome!",
    Body:    `<img src="cid:logo"><h1>Hello</h1>`,
    Attachments: []plunk.Attachment{{
        Filename:    "logo.png",
        Content:     base64.StdEncoding.EncodeToString(logo),
        ContentType: "image/png",
        Disposition: plunk.DispositionInline,
        ContentID:   "logo",
    }},
})
```

Set `Delivery` to schedule the email, or to limit how often a recipient gets it:

```go
resp, err := client.Send(ctx, &plunk.SendRequest{
    To:       []plunk.Address{plunk.Addr("recipient@example.com")},
    From:     plunk.Address{Name: "Acme", Email: "hello@acme.com"},
    Template: "template_id",
    Delivery: &plunk.Delivery{
        At:       "2026-11-01T09:00:00Z",
        Throttle: &plunk.Throttle{Window: "24h"},
    },
})
for _, email := range resp.Emails {
    fmt.Println(email.Contact.Email, email.Status) // Queued, scheduled or throttled.
}
```

An email can be scheduled at most 30 days ahead. A throttled email is not an
error: its status is `plunk.SendThrottled`, and nothing is sent. Without a
`Window`, each recipient gets the email only once, ever. If you send without a
template, `Throttle` needs a `Key` that identifies the notification.

### Emails

Use the ID returned by `Send` to look up an email. Until a scheduled email goes
out, you can also move or cancel it:

```go
// Get an email
email, err := client.GetEmail(ctx, "email_id")
fmt.Println(email.Status)

// Send a scheduled email at another time
email, err := client.RescheduleEmail(ctx, "email_id", &plunk.RescheduleEmailRequest{
    At: "2026-11-02T09:00:00Z",
})

// Cancel a scheduled email
email, err := client.CancelEmail(ctx, "email_id")
```

Once the email is sending, sent or cancelled, the last two fail with the error
code `EMAIL_NOT_SCHEDULED`.

### Track Event

This requires a public API key. See [Create a Client](#create-a-client).

```go
resp, err := client.Track(ctx, &plunk.TrackRequest{
    Email: "user@example.com",
    Event: "signup",
})
```

### Verify Email

```go
resp, err := client.Verify(ctx, &plunk.VerifyRequest{
    Email: "user@example.com",
})
fmt.Println(resp.Valid)
if resp.IsTypo {
    fmt.Println("Did you mean", resp.SuggestedEmail)
}
```

### Contacts

```go
// Create or update a contact
contact, err := client.CreateContact(ctx, &plunk.CreateContactRequest{
    Email: "user@example.com",
    Data:  map[string]any{"plan": "premium"},
})

// Get a contact
contact, err := client.GetContact(ctx, "contact_id")

// Update a contact
contact, err := client.UpdateContact(ctx, "contact_id", &plunk.UpdateContactRequest{
    Email: "new@example.com",
    Data:  map[string]any{"plan": "enterprise"},
})

// Delete a contact
err := client.DeleteContact(ctx, "contact_id")

// List contacts
list, err := client.ListContacts(ctx, &plunk.ListContactsRequest{
    Limit:  20,
    Search: "user@example.com",
})
```

### Templates

```go
// Create a template
tmpl, err := client.CreateTemplate(ctx, &plunk.CreateTemplateRequest{
    Name:    "Welcome",
    Subject: "Welcome!",
    Body:    "<h1>Hello</h1>",
    From:    "hello@acme.com",
    Type:    plunk.TemplateTransactional,
})

// List templates
list, err := client.ListTemplates(ctx, &plunk.ListTemplatesRequest{
    Page:     1,
    PageSize: 10,
    Type:     plunk.TemplateMarketing,
})
```

### Campaigns

```go
// Create a campaign
campaign, err := client.CreateCampaign(ctx, &plunk.CreateCampaignRequest{
    Name:         "Launch",
    Subject:      "We're live!",
    Body:         "<h1>Hello</h1>",
    From:         "hello@acme.com",
    AudienceType: plunk.AudienceAll,
})

// Create a campaign for the contacts matching a filter
campaign, err := client.CreateCampaign(ctx, &plunk.CreateCampaignRequest{
    Name:         "Premium Launch",
    Subject:      "We're live!",
    Body:         "<h1>Hello</h1>",
    From:         "hello@acme.com",
    AudienceType: plunk.AudienceFiltered,
    AudienceCondition: &plunk.FilterCondition{
        Logic: plunk.LogicAnd,
        Groups: []plunk.FilterGroup{
            {Filters: []plunk.Filter{
                {Field: "data.plan", Operator: plunk.OpEquals, Value: "premium"},
            }},
        },
    },
})

// List campaigns
list, err := client.ListCampaigns(ctx, &plunk.ListCampaignsRequest{
    Status: plunk.CampaignDraft,
})

// Send a campaign immediately
err := client.SendCampaign(ctx, "campaign_id", &plunk.SendCampaignRequest{})

// Schedule a campaign
scheduled := "2025-06-01T10:00:00Z"
err := client.SendCampaign(ctx, "campaign_id", &plunk.SendCampaignRequest{
    ScheduledFor: &scheduled,
})
```

### Segments

```go
// Create a segment
segment, err := client.CreateSegment(ctx, &plunk.CreateSegmentRequest{
    Name: "Premium Users",
    Condition: &plunk.FilterCondition{
        Logic: plunk.LogicAnd,
        Groups: []plunk.FilterGroup{
            {Filters: []plunk.Filter{
                {Field: "data.plan", Operator: plunk.OpEquals, Value: "premium"},
                {Field: "email.opened", Operator: plunk.OpTriggeredWithin, Value: 14, Unit: plunk.UnitDays},
            }},
        },
    },
    TrackMembership: true,
})

// Create a segment with manually managed members
segment, err := client.CreateSegment(ctx, &plunk.CreateSegmentRequest{
    Name: "Beta Testers",
    Type: plunk.SegmentStatic,
})

// List segments
segments, err := client.ListSegments(ctx)
```

### Error Handling

API errors are returned as `*plunk.Error` and can be inspected with `errors.As`:

```go
var apiErr *plunk.Error
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
    for _, fe := range apiErr.Errors {
        fmt.Println(fe.Field, fe.Message)
    }
}
```

Include `apiErr.RequestID` when contacting Plunk support.
