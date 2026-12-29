package givebutter

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ErrBlankID is returned, before anything is sent, for an id that is empty,
// zero or negative, or made of dots alone: the path without it would name
// something else, such as the whole collection.
var ErrBlankID = errors.New("givebutter: a blank id can't go in a path")

// ErrLastPage is returned by Page.Next when no page follows.
var ErrLastPage = errors.New("givebutter: there is no next page")

// ConnectionError means the request got no answer: DNS, TLS, a timeout, a
// dropped connection. Err is the cause, which errors.Is and errors.As see
// through.
//
// A call whose own context was cancelled or ran out of time does not return
// a ConnectionError but an error wrapping the context's.
type ConnectionError struct {
	Host string
	Err  error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("givebutter: could not reach %s: %v", e.Host, e.Err)
}

// Unwrap returns the cause.
func (e *ConnectionError) Unwrap() error { return e.Err }

// APIError means Givebutter answered with something other than success.
// Every such failure is an APIError, and most are returned as one of the
// narrower types below, which wrap it: errors.As finds either.
type APIError struct {
	// Method and Path are the request's, the path without its query.
	Method string
	Path   string
	// StatusCode is the HTTP status of the answer.
	StatusCode int
	// Message is what Givebutter said was wrong, or empty when it gave no
	// reason. It is cut short at 200 characters.
	Message string
	// Body is the answer's body as it came, usually JSON.
	Body []byte
	// Header is the answer's headers.
	Header http.Header
}

func (e *APIError) Error() string {
	text := fmt.Sprintf("givebutter: %s %s: HTTP %d", e.Method, e.Path, e.StatusCode)
	if e.Message != "" {
		text += ": " + e.Message
	}
	return text
}

// ClientError is a 4xx: the request was wrong, so sending it again won't
// help. A 4xx with a type of its own below is a ClientError too, and one
// without is returned as a ClientError itself, as is a redirect, which the
// library does not follow.
type ClientError struct{ *APIError }

// Unwrap returns the APIError.
func (e *ClientError) Unwrap() error { return e.APIError }

// AuthenticationError is a 401: the API key is missing, wrong or revoked.
type AuthenticationError struct{ *ClientError }

// Unwrap returns the ClientError.
func (e *AuthenticationError) Unwrap() error { return e.ClientError }

// AuthorizationError is a 403: the key is valid but may not do this.
type AuthorizationError struct{ *ClientError }

// Unwrap returns the ClientError.
func (e *AuthorizationError) Unwrap() error { return e.ClientError }

// NotFoundError is a 404: there is no such record, or no such endpoint.
type NotFoundError struct{ *ClientError }

// Unwrap returns the ClientError.
func (e *NotFoundError) Unwrap() error { return e.ClientError }

// ConflictError is a 409: the request conflicts with the state of the
// record, such as deleting a campaign that has raised money.
type ConflictError struct{ *ClientError }

// Unwrap returns the ClientError.
func (e *ConflictError) Unwrap() error { return e.ClientError }

// ValidationError is a 422: Givebutter rejected what was sent.
type ValidationError struct {
	*ClientError
	// Fields maps each field Givebutter complained of to its complaints.
	// It is empty when the answer named none.
	Fields map[string][]string
}

// Unwrap returns the ClientError.
func (e *ValidationError) Unwrap() error { return e.ClientError }

// RateLimitError is a 429 that outlasted the retries.
type RateLimitError struct{ *ClientError }

// Unwrap returns the ClientError.
func (e *RateLimitError) Unwrap() error { return e.ClientError }

// ServerError is a 5xx. A 500, 502, 503 or 504 is returned only once the
// retries have run out.
type ServerError struct{ *APIError }

// Unwrap returns the APIError.
func (e *ServerError) Unwrap() error { return e.APIError }

// newAPIError is the error for an answer that was not a success.
func newAPIError(method, path string, got *answer) error {
	base := &APIError{Method: method, Path: path, StatusCode: got.status, Body: got.body, Header: got.header}
	var body map[string]json.RawMessage
	isObject := json.Unmarshal(got.body, &body) == nil
	base.Message = message(got.body, body, isObject)

	if got.status >= 500 {
		return &ServerError{base}
	}
	client := &ClientError{base}
	switch got.status {
	case http.StatusUnauthorized:
		return &AuthenticationError{client}
	case http.StatusForbidden:
		return &AuthorizationError{client}
	case http.StatusNotFound:
		return &NotFoundError{client}
	case http.StatusConflict:
		return &ConflictError{client}
	case http.StatusUnprocessableEntity:
		return &ValidationError{ClientError: client, Fields: fieldErrors(body["errors"])}
	case http.StatusTooManyRequests:
		return &RateLimitError{client}
	}
	return client
}

// message finds what Givebutter said was wrong. Its error bodies are
// usually {"message": ...}; a 409 nests the message under "error". A body
// that is not a JSON object is shown as it came.
func message(raw []byte, body map[string]json.RawMessage, isObject bool) string {
	text := string(raw)
	if isObject {
		text = ""
		var nested struct {
			Message string `json:"message"`
		}
		switch {
		case json.Unmarshal(body["message"], &text) == nil && text != "":
		case json.Unmarshal(body["error"], &nested) == nil && nested.Message != "":
			text = nested.Message
		default:
			_ = json.Unmarshal(body["error"], &text)
		}
	}
	text = strings.TrimSpace(text)
	if runes := []rune(text); len(runes) > 200 {
		text = string(runes[:200])
	}
	return text
}

// fieldErrors reads the "errors" of a 422: each field with a list of
// complaints, or with a single one.
func fieldErrors(raw json.RawMessage) map[string][]string {
	var byField map[string]json.RawMessage
	if json.Unmarshal(raw, &byField) != nil {
		return nil
	}
	fields := make(map[string][]string, len(byField))
	for field, value := range byField {
		var list []string
		var one string
		switch {
		case json.Unmarshal(value, &list) == nil:
			fields[field] = list
		case json.Unmarshal(value, &one) == nil:
			fields[field] = []string{one}
		}
	}
	return fields
}
