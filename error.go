package plunk

import (
	"encoding/json"
	"fmt"
)

// Error represents an error response from the Plunk API. It can be inspected
// using [errors.As].
//
// If the response body is not in the format used by the Plunk API, Message
// holds the raw body and only StatusCode is set besides it.
type Error struct {
	// StatusCode is the HTTP status code of the response.
	StatusCode int `json:"-"`

	// Code is the machine-readable error code, such as "VALIDATION_ERROR".
	Code string `json:"code"`

	Message string `json:"message"`

	// RequestID identifies the request when contacting Plunk support.
	RequestID string `json:"requestId"`

	// Errors lists the fields that failed validation.
	Errors []FieldError `json:"errors"`

	// Details holds additional context about the error.
	Details any `json:"details"`

	// Suggestion is a hint for fixing the request.
	Suggestion string `json:"suggestion"`
}

// FieldError describes a request field that failed validation.
type FieldError struct {
	// Field is the dot-path of the field, such as "attachments.0.filename".
	Field string `json:"field"`

	Message string `json:"message"`

	// Code is the validation issue code, such as "invalid_type".
	Code string `json:"code"`

	// Received is the value that was received, when available.
	Received any `json:"received"`
}

func (e *Error) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("plunk: %s (status %d)", e.Message, e.StatusCode)
	}
	return fmt.Sprintf("plunk: %s (status %d, code %s)", e.Message, e.StatusCode, e.Code)
}

// parseError returns the [Error] for a response with the given status code and
// body.
func parseError(statusCode int, body []byte) *Error {
	var envelope struct {
		Error *Error `json:"error"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || envelope.Error == nil {
		return &Error{StatusCode: statusCode, Message: string(body)}
	}
	envelope.Error.StatusCode = statusCode
	return envelope.Error
}
