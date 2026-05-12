package ask4me

import (
	"context"
	"net/http"
	"time"
)

// ---------------------------------------------------------------------------
// Auth mode
// ---------------------------------------------------------------------------

// AuthMode selects how the API key is transmitted.
type AuthMode int

const (
	// AuthBearer sends the key as an Authorization: Bearer header (default, recommended).
	AuthBearer AuthMode = iota
	// AuthQueryKey sends the key as a ?key= query parameter.
	// Use this only when you cannot set request headers (e.g. some shell environments).
	// Query params may be logged by proxies — prefer AuthBearer when possible.
	AuthQueryKey
)

// ---------------------------------------------------------------------------
// AskOptions
// ---------------------------------------------------------------------------

// AskOptions configures a single Ask call.
type AskOptions struct {
	// Endpoint is the full URL of the Ask4Me API (required).
	// Example: "http://localhost:8080/v1/ask"
	Endpoint string

	// APIKey is the bearer token (ASK4ME_API_KEY on the server side).
	APIKey string

	// AuthMode controls how the API key is sent (default: AuthBearer).
	AuthMode AuthMode

	// Payload is the typed request payload. Takes priority over RawPayload.
	Payload *Payload

	// RawPayload allows passing an arbitrary map or struct as the request body.
	// Ignored when Payload is set.
	RawPayload any

	// Stream selects SSE streaming mode (stream=true).
	// When false (default) the SDK uses nonStream mode: the call blocks until
	// the server returns a single JSON response.
	Stream bool

	// OnEvent is called for every SSE event received (only used in Stream mode).
	OnEvent func(ev *Event)

	// Context controls cancellation and timeouts. Defaults to context.Background().
	Context context.Context

	// MaxRetries is the maximum number of reconnect attempts in SSE mode.
	// 0 means unlimited (default).
	MaxRetries int

	// InitialBackoff is the starting sleep between SSE reconnects (default 200 ms).
	InitialBackoff time.Duration

	// MaxBackoff caps the exponential back-off for SSE reconnects (default 2 s).
	MaxBackoff time.Duration

	// RequestID resumes an existing request. Must start with "req_".
	RequestID string

	// LastEventID resumes SSE streaming from a specific event (SSE mode only).
	LastEventID string

	// HTTPClient allows injecting a custom *http.Client.
	HTTPClient *http.Client
}

// payload returns the effective payload to serialise, preferring the typed
// Payload field over RawPayload.
func (o *AskOptions) payload() (any, error) {
	if o.Payload != nil {
		if err := o.Payload.Validate(); err != nil {
			return nil, err
		}
		return o.Payload, nil
	}
	return o.RawPayload, nil
}

// ---------------------------------------------------------------------------
// AskResult
// ---------------------------------------------------------------------------

// AskResult is returned by Ask after the request completes.
type AskResult struct {
	// RequestID is the server-assigned (or pre-generated) request ID.
	RequestID string
	// LastEventID is the last SSE event ID seen (useful for resuming SSE streams).
	LastEventID string
	// Events contains all SSE events received in order (SSE mode only).
	Events []*Event
	// Result is the terminal event: "user.submitted", "request.expired", or
	// "notify.failed". Also set in nonStream mode via NonStreamResponse.ToEvent().
	Result *Event
}
