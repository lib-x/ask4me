package ask4me

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// askSSE calls POST /v1/ask?stream=true and consumes the SSE stream,
// reconnecting with back-off on transient failures.
func askSSE(opts AskOptions) (*AskResult, error) {
	initialBackoff := coalesceBackoff(opts.InitialBackoff, 200*time.Millisecond)
	maxBackoff := coalesceBackoff(opts.MaxBackoff, 2*time.Second)
	noRetryLimit := opts.MaxRetries == 0

	requestID := opts.RequestID
	lastEventID := opts.LastEventID
	attempt := 0
	backoff := initialBackoff

	var (
		events     []*Event
		finalEvent *Event
		done       bool
	)

	for !done {
		if !noRetryLimit && attempt > opts.MaxRetries {
			return nil, fmt.Errorf("ask4me: maxRetries exceeded")
		}

		u, err := buildURL(opts.Endpoint, true, opts.AuthMode, opts.APIKey, requestID, lastEventID)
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
		req.Header.Set("Accept", "text/event-stream")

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

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			return nil, fmt.Errorf("ask4me: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}

		if hdr := resp.Header.Get("X-Ask4Me-Request-Id"); hdr != "" && requestID == "" {
			requestID = hdr
		}

		sawDone, terminal, updReqID, updLastID, streamErr := consumeSSE(
			resp, requestID, lastEventID, &events, opts.OnEvent,
		)
		if updReqID != "" {
			requestID = updReqID
		}
		if updLastID != "" {
			lastEventID = updLastID
		}
		if terminal != nil {
			finalEvent = terminal
		}

		if sawDone || finalEvent != nil {
			done = true
			break
		}

		if streamErr != nil {
			if requestID != "" {
				if serr := sleepCtx(opts.Context, backoff); serr != nil {
					return nil, serr
				}
				backoff = nextBackoff(backoff, maxBackoff)
				attempt++
				continue
			}
			return nil, streamErr
		}

		if requestID == "" {
			return nil, fmt.Errorf("ask4me: stream ended before request_id was received")
		}

		// Normal reconnect (stream ended without [DONE] or terminal event).
		if serr := sleepCtx(opts.Context, backoff); serr != nil {
			return nil, serr
		}
		backoff = nextBackoff(backoff, maxBackoff)
		attempt++
	}

	return &AskResult{
		RequestID:   requestID,
		LastEventID: lastEventID,
		Events:      events,
		Result:      finalEvent,
	}, nil
}

// ---------------------------------------------------------------------------
// SSE parsing
// ---------------------------------------------------------------------------

func consumeSSE(
	resp *http.Response,
	requestID, lastEventID string,
	events *[]*Event,
	onEvent func(*Event),
) (sawDone bool, finalEvent *Event, updReqID, updLastID string, err error) {
	defer resp.Body.Close()

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		data := parseSSELine(line)
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			sawDone = true
			break
		}

		var ev Event
		if jsonErr := json.Unmarshal([]byte(data), &ev); jsonErr != nil {
			continue
		}

		if ev.RequestID != "" && requestID == "" {
			requestID = ev.RequestID
		}
		if ev.ID != "" {
			lastEventID = ev.ID
		}

		ptr := &ev
		*events = append(*events, ptr)
		if onEvent != nil {
			onEvent(ptr)
		}
		if ptr.IsTerminal() {
			finalEvent = ptr
		}
	}

	if scanErr := scanner.Err(); scanErr != nil {
		err = fmt.Errorf("ask4me: stream read: %w", scanErr)
	}
	return sawDone, finalEvent, requestID, lastEventID, err
}

func parseSSELine(line string) string {
	if !strings.HasPrefix(line, "data:") {
		return ""
	}
	return strings.TrimLeft(line[5:], " ")
}
