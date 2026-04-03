// Package auth defines the authentication strategy interface and implementations.
package auth

import (
	"fmt"
	"net/http"
)

// BearerAuth applies Bearer token authentication to outgoing requests.
type BearerAuth struct {
	token string
}

// NewBearerAuth constructs a BearerAuth provider.
func NewBearerAuth(token string) *BearerAuth {
	return &BearerAuth{token: token}
}

// Apply sets the Authorization: Bearer <token> header.
func (a *BearerAuth) Apply(req *http.Request) error {
	if a.token == "" {
		return fmt.Errorf("bearer token must not be empty")
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	return nil
}
