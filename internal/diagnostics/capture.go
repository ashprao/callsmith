// Package diagnostics provides request capture and sensitive-value masking for Callsmith.
package diagnostics

// CapturedRequest holds the diagnostic information produced during SigV4 signing.
// It contains no raw credential values — all sensitive fields are pre-masked before
// being stored here.
type CapturedRequest struct {
	Version           int    `json:"version"`
	CanonicalRequest  string `json:"canonical_request"`
	StringToSign      string `json:"string_to_sign"`
	SignedHeaders      string `json:"signed_headers"`
	MaskedAccessKeyID string `json:"masked_access_key_id"`
}

// NewCapturedRequest returns a zero-value CapturedRequest with Version set to 1.
func NewCapturedRequest() CapturedRequest {
	return CapturedRequest{Version: 1}
}
