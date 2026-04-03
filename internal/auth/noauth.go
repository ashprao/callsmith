// Package auth defines the authentication strategy interface and implementations.
package auth

import "net/http"

// NoAuth is an AuthProvider that makes no modifications to the request.
type NoAuth struct{}

// NewNoAuth constructs a NoAuth provider.
func NewNoAuth() *NoAuth { return &NoAuth{} }

// Apply is a no-op for unauthenticated requests.
func (a *NoAuth) Apply(_ *http.Request) error { return nil }
