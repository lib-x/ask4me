package ask4me

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// buildURL constructs the request URL, adding stream, auth-key, resume params.
func buildURL(endpoint string, stream bool, auth AuthMode, apiKey, requestID, lastEventID string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	if stream {
		q.Set("stream", "true")
	}
	if auth == AuthQueryKey && apiKey != "" {
		q.Set("key", apiKey)
	}
	if requestID != "" {
		q.Set("request_id", requestID)
	}
	if lastEventID != "" {
		q.Set("last_event_id", lastEventID)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// marshalPayload returns the JSON body bytes for a request.
// On resume requests (requestID already known) the body is empty.
func marshalPayload(opts AskOptions, requestID string) ([]byte, error) {
	if requestID != "" {
		// Resume: server already has the payload, send empty body.
		return nil, nil
	}
	p, err := opts.payload()
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, nil
	}
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("ask4me: marshal payload: %w", err)
	}
	return b, nil
}

// newRequest builds an HTTP POST request with appropriate auth header.
func newRequest(ctx context.Context, auth AuthMode, apiKey, u string, body []byte) (*http.Request, error) {
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if auth == AuthBearer {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	// AuthQueryKey: key is already in the URL, no header needed.
	return req, nil
}
