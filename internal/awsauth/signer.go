// Package awsauth provides AWS credential resolution and SigV4 signing for Callsmith.
package awsauth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/ashprao/callsmith/internal/diagnostics"
)

// Signer performs AWS Signature Version 4 signing on outgoing HTTP requests.
type Signer struct {
	inner *v4.Signer
}

// NewSigner constructs a Signer.
func NewSigner() *Signer {
	return &Signer{inner: v4.NewSigner()}
}

// Sign applies SigV4 to req using the provided credentials, service, and region.
// It adds the Authorization, X-Amz-Date, and (when present) X-Amz-Security-Token
// headers. It returns a CapturedRequest containing masked diagnostic information
// for optional display in the debug panel.
func (s *Signer) Sign(
	ctx context.Context,
	req *http.Request,
	creds aws.Credentials,
	service, region string,
) (diagnostics.CapturedRequest, error) {
	// Buffer the body so we can compute its SHA-256 hash and still send it.
	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return diagnostics.NewCapturedRequest(), fmt.Errorf("read request body for signing: %w", err)
		}
		req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		req.ContentLength = int64(len(bodyBytes))
	}

	payloadHash := hashPayload(bodyBytes)

	if err := s.inner.SignHTTP(ctx, creds, req, payloadHash, service, region, time.Now()); err != nil {
		return diagnostics.NewCapturedRequest(), fmt.Errorf("sigv4 sign: %w", err)
	}

	captured := diagnostics.NewCapturedRequest()
	captured.MaskedAccessKeyID = diagnostics.MaskAccessKeyID(creds.AccessKeyID)
	captured.SignedHeaders = req.Header.Get("Authorization")
	// CanonicalRequest and StringToSign require a custom signing implementation
	// to extract from the SDK. This is a Phase 2 debug enhancement.
	return captured, nil
}

// hashPayload returns the lowercase hex SHA-256 hash of b. An empty or nil
// slice returns the hash of the empty string.
func hashPayload(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
