// Package auth defines the authentication strategy interface and implementations.
package auth

import "net/http"

// BasicAuth applies HTTP Basic Authentication to outgoing requests.
type BasicAuth struct {
	username string
	password string
}

// NewBasicAuth constructs a BasicAuth provider.
func NewBasicAuth(username, password string) *BasicAuth {
	return &BasicAuth{username: username, password: password}
}

// Apply sets the Authorization header using RFC 7617 Basic encoding.
func (a *BasicAuth) Apply(req *http.Request) error {
	req.SetBasicAuth(a.username, a.password)
	return nil
}
