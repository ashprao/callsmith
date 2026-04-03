// Package app implements the Application Layer for Callsmith.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ashprao/callsmith/internal/auth"
	"github.com/ashprao/callsmith/internal/diagnostics"
	"github.com/ashprao/callsmith/internal/transport"
)

// maxBodyBytes is the NFR-09 cap: body display is limited to 5 MB.
const maxBodyBytes = 5 * 1024 * 1024

// Result is delivered on the channel returned by Executor.Execute.
type Result struct {
	Response Response
	Captured diagnostics.CapturedRequest
	Err      error
}

// Executor orchestrates request building, auth, sending, and response parsing.
// It holds an auth.HTTPRequestSigner so it can construct SigV4 providers without
// importing internal/awsauth directly.
type Executor struct {
	client *transport.Client
	signer auth.HTTPRequestSigner
}

// NewExecutor constructs an Executor. Both arguments are required.
func NewExecutor(client *transport.Client, signer auth.HTTPRequestSigner) *Executor {
	return &Executor{client: client, signer: signer}
}

// Execute sends the request described by session in a goroutine and returns a
// channel on which exactly one Result will be sent. debugEnabled is reserved for
// future per-request diagnostic capture control. The caller must pass a
// cancellable context to support the Cancel button (FR-09).
func (e *Executor) Execute(ctx context.Context, session Session, debugEnabled bool) <-chan Result {
	ch := make(chan Result, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ch <- Result{Err: fmt.Errorf("unexpected panic: %v", r)}
			}
		}()
		ch <- e.execute(ctx, session)
	}()
	return ch
}

func (e *Executor) execute(ctx context.Context, session Session) Result {
	// Validate URL — reject anything that is not http or https (security req).
	u, err := url.Parse(session.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Result{Err: fmt.Errorf("invalid URL %q: must use http or https scheme", session.URL)}
	}

	// Merge query params from the session into the URL.
	q := u.Query()
	for k, v := range session.QueryParams {
		if k != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	// Build the request.
	var bodyReader io.Reader
	if session.Body != "" {
		bodyReader = strings.NewReader(session.Body)
	}
	req, err := http.NewRequest(string(session.Method), u.String(), bodyReader)
	if err != nil {
		return Result{Err: fmt.Errorf("build request: %w", err)}
	}

	// Copy headers.
	for k, v := range session.Headers {
		if k != "" {
			req.Header.Set(k, v)
		}
	}

	// Apply authentication via the strategy pattern — all modes including SigV4
	// go through provider.Apply(req). The executor never handles AWS logic directly.
	provider, err := e.buildProvider(ctx, session)
	if err != nil {
		return Result{Err: err}
	}
	if err := provider.Apply(req); err != nil {
		return Result{Err: fmt.Errorf("apply auth: %w", err)}
	}

	// Extract debug capture if this is an AWS signing provider.
	var captured diagnostics.CapturedRequest
	switch p := provider.(type) {
	case *auth.SigV4Auth:
		captured = p.Captured
	case *auth.AWSKeysAuth:
		captured = p.Captured
	}

	// Send.
	start := time.Now()
	resp, err := e.client.Execute(ctx, req)
	elapsed := time.Since(start)
	if err != nil {
		return Result{Err: err, Captured: captured}
	}
	defer resp.Body.Close()

	// Read body — cap at maxBodyBytes per NFR-09.
	limitReader := io.LimitReader(resp.Body, maxBodyBytes+1)
	rawBody, err := io.ReadAll(limitReader)
	if err != nil {
		return Result{Err: fmt.Errorf("read response body: %w", err)}
	}
	truncated := false
	if len(rawBody) > maxBodyBytes {
		rawBody = rawBody[:maxBodyBytes]
		truncated = true
	}

	// Collect response headers.
	headers := make(map[string]string, len(resp.Header))
	for k, vs := range resp.Header {
		headers[k] = strings.Join(vs, ", ")
	}

	// Pretty-print JSON body — already off the main goroutine (FR-09 / NFR-09).
	bodyStr := prettyJSON(rawBody)

	return Result{
		Response: Response{
			StatusCode:     resp.StatusCode,
			StatusText:     resp.Status,
			Headers:        headers,
			Body:           bodyStr,
			BodyTruncated:  truncated,
			ResponseTimeMs: elapsed.Milliseconds(),
		},
		Captured: captured,
	}
}

// buildProvider constructs the appropriate AuthProvider for the session.
func (e *Executor) buildProvider(ctx context.Context, s Session) (auth.AuthProvider, error) {
	switch s.AuthMode {
	case auth.AuthModeNone:
		return auth.NewNoAuth(), nil
	case auth.AuthModeBasic:
		return auth.NewBasicAuth(s.BasicUser, s.BasicPass), nil
	case auth.AuthModeBearer:
		if s.BearerToken == "" {
			return nil, fmt.Errorf("bearer token is required")
		}
		return auth.NewBearerAuth(s.BearerToken), nil
	case auth.AuthModeAPIKey:
		if s.APIKeyName == "" {
			return nil, fmt.Errorf("API key name is required")
		}
		return auth.NewAPIKeyAuth(s.APIKeyName, s.APIKeyValue, s.APIKeyInHeader), nil
	case auth.AuthModeSigV4:
		return auth.NewSigV4Auth(ctx, s.AWSProfile, s.AWSRegion, s.AWSService, e.signer), nil
	case auth.AuthModeAWSKeys:
		return auth.NewAWSKeysAuth(ctx, s.AWSAccessKey, s.AWSSecretKey, s.AWSSessionToken, s.AWSRegion, s.AWSService, e.signer), nil
	default:
		return auth.NewNoAuth(), nil
	}
}

// prettyJSON attempts to pretty-print b as JSON. If b is not valid JSON, the
// original bytes are returned as a string. Running in a goroutine, so the cost
// of indenting even a large payload is acceptable (~10 ms for 1 MB).
func prettyJSON(b []byte) string {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, trimmed, "", "  "); err != nil {
		return string(b) // not JSON — return as-is
	}
	return buf.String()
}
