package ask4me

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// askNonStream calls POST /v1/ask (no stream=true) and waits for the server
// to return a single JSON response once the user submits or the request expires.
func askNonStream(opts AskOptions) (*AskResult, error) {
	initialBackoff := coalesceBackoff(opts.InitialBackoff, 200*time.Millisecond)
	maxBackoff := coalesceBackoff(opts.MaxBackoff, 2*time.Second)
	noRetryLimit := opts.MaxRetries == 0

	requestID := opts.RequestID
	attempt := 0
	backoff := initialBackoff

	for {
		if !noRetryLimit && attempt > opts.MaxRetries {
			return nil, fmt.Errorf("ask4me: maxRetries exceeded")
		}

		u, err := buildURL(opts.Endpoint, false, opts.AuthMode, opts.APIKey, requestID, "")
		if err != nil {
			return nil, fmt.Errorf("ask4me: invalid endpoint: %w", err)
		}

		body, err := marshalPayload(opts, requestID)
		if err != nil {
			return nil, err
		}

		req, err := newRequest(opts.Context, opts.AuthMode, opts.APIKey, u, body)
		if err != nil {
			return nil, fmt.Errorf("ask4me: %w", err)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := opts.HTTPClient.Do(req)
		if err != nil {
			if requestID != "" {
				if serr := sleepCtx(opts.Context, backoff); serr != nil {
					return nil, serr
				}
				backoff = nextBackoff(backoff, maxBackoff)
				attempt++
				continue
			}
			return nil, fmt.Errorf("ask4me: request failed: %w", err)
		}

		data, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("ask4me: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
		}
		if readErr != nil {
			if requestID != "" {
				if serr := sleepCtx(opts.Context, backoff); serr != nil {
					return nil, serr
				}
				backoff = nextBackoff(backoff, maxBackoff)
				attempt++
				continue
			}
			return nil, fmt.Errorf("ask4me: read response: %w", readErr)
		}

		// Grab request ID from header on first call.
		if hdr := resp.Header.Get("X-Ask4Me-Request-Id"); hdr != "" && requestID == "" {
			requestID = hdr
		}

		var nsResp NonStreamResponse
		if err := json.Unmarshal(data, &nsResp); err != nil {
			return nil, fmt.Errorf("ask4me: decode response: %w", err)
		}
		if nsResp.RequestID != "" {
			requestID = nsResp.RequestID
		}

		ev := nsResp.ToEvent()
		return &AskResult{
			RequestID:   requestID,
			LastEventID: nsResp.LastEventID,
			Events:      []*Event{ev},
			Result:      ev,
		}, nil
	}
}
