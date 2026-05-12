package ask4me

import (
	"context"
	"fmt"
	"net/http"
)

// Ask is the package-level function; it dispatches to SSE or nonStream mode.
func Ask(opts AskOptions) (*AskResult, error) {
	if opts.Endpoint == "" {
		return nil, fmt.Errorf("ask4me: endpoint is required")
	}
	if opts.APIKey == "" {
		return nil, fmt.Errorf("ask4me: apiKey is required")
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = http.DefaultClient
	}
	if opts.Context == nil {
		opts.Context = context.Background()
	}

	if opts.Stream {
		return askSSE(opts)
	}
	return askNonStream(opts)
}
