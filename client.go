package ask4me

import (
	"fmt"
	"net/http"
)

// Client holds shared defaults and can be re-used across many calls.
type Client struct {
	endpoint   string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a reusable Client. Both endpoint and apiKey are required.
// An optional custom *http.Client may be provided as the third argument.
func NewClient(endpoint, apiKey string, httpClient ...*http.Client) (*Client, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("ask4me: endpoint is required")
	}
	if apiKey == "" {
		return nil, fmt.Errorf("ask4me: apiKey is required")
	}
	c := &Client{endpoint: endpoint, apiKey: apiKey, httpClient: http.DefaultClient}
	if len(httpClient) > 0 && httpClient[0] != nil {
		c.httpClient = httpClient[0]
	}
	return c, nil
}

// Ask sends a request using the client's defaults merged with opts.
func (c *Client) Ask(opts AskOptions) (*AskResult, error) {
	if opts.Endpoint == "" {
		opts.Endpoint = c.endpoint
	}
	if opts.APIKey == "" {
		opts.APIKey = c.apiKey
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = c.httpClient
	}
	return Ask(opts)
}
