// Package auth defines the authentication strategy interface and implementations.
package auth

import (
	"fmt"
	"net/http"
)

// APIKeyAuth applies API key authentication via a header or query parameter.
type APIKeyAuth struct {
	name     string
	value    string
	inHeader bool // true = set as header; false = set as query parameter
}

// NewAPIKeyAuth constructs an APIKeyAuth provider.
func NewAPIKeyAuth(name, value string, inHeader bool) *APIKeyAuth {
	return &APIKeyAuth{name: name, value: value, inHeader: inHeader}
}

// Apply adds the API key to either the request header or the query string.
func (a *APIKeyAuth) Apply(req *http.Request) error {
	if a.name == "" {
		return fmt.Errorf("API key name must not be empty")
	}
	if a.inHeader {
		req.Header.Set(a.name, a.value)
	} else {
		q := req.URL.Query()
		q.Set(a.name, a.value)
		req.URL.RawQuery = q.Encode()
	}
	return nil
}
