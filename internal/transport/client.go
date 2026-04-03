// Package transport provides the HTTP client wrapper for Callsmith.
// It has no knowledge of authentication — it receives a fully-built,
// pre-signed *http.Request and executes it.
package transport

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const DefaultTimeout = 30 * time.Second

// Client wraps net/http.Client with a configurable timeout.
type Client struct {
	http *http.Client
}

// NewClient constructs a Client. If timeout is zero, DefaultTimeout is used.
func NewClient(timeout time.Duration) *Client {
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	return &Client{
		http: &http.Client{Timeout: timeout},
	}
}

// Execute sends req using the underlying HTTP client. The request's context is
// honoured for cancellation. Returns the raw *http.Response; the caller is
// responsible for closing the body.
func (c *Client) Execute(ctx context.Context, req *http.Request) (*http.Response, error) {
	req = req.WithContext(ctx)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http execute: %w", err)
	}
	return resp, nil
}
