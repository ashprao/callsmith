// Package app implements the Application Layer for Callsmith — request state,
// execution orchestration, and history management. It has no dependency on
// internal/ui and no direct HTTP calls.
package app

import (
	"time"

	"github.com/ashprao/callsmith/internal/auth"
)

// HTTPMethod is a typed constant for HTTP request methods.
type HTTPMethod string

const (
	MethodGET     HTTPMethod = "GET"
	MethodPOST    HTTPMethod = "POST"
	MethodPUT     HTTPMethod = "PUT"
	MethodPATCH   HTTPMethod = "PATCH"
	MethodDELETE  HTTPMethod = "DELETE"
	MethodHEAD    HTTPMethod = "HEAD"
	MethodOPTIONS HTTPMethod = "OPTIONS"
)

// AllMethods is the ordered list used to populate the method selector in the UI.
var AllMethods = []HTTPMethod{
	MethodGET,
	MethodPOST,
	MethodPUT,
	MethodPATCH,
	MethodDELETE,
	MethodHEAD,
	MethodOPTIONS,
}

// Session holds the current request state as edited in the composer. It is the
// canonical source of truth for what will be sent. The UI layer reads from and
// writes to this struct via the Application Layer — it does not own its own
// copy of request state.
type Session struct {
	Method      HTTPMethod
	URL         string
	Headers     map[string]string
	QueryParams map[string]string
	Body        string

	// Auth configuration
	AuthMode auth.AuthMode

	// Basic auth
	BasicUser string
	BasicPass string

	// Bearer token
	BearerToken string

	// API key
	APIKeyName     string
	APIKeyValue    string
	APIKeyInHeader bool // true = header, false = query param

	// Display-only metadata populated from history records — not sent in HTTP requests.
	StatusCode int
	Timestamp  time.Time

	// AWS SigV4 / AWS Profile
	AWSProfile string
	AWSRegion  string
	AWSService string // defaults to "execute-api"

	// AWS Keys (static credentials — held in memory only, never written to disk)
	AWSAccessKey    string
	AWSSecretKey    string
	AWSSessionToken string
}

// NewSession returns a Session with sensible defaults.
func NewSession() Session {
	return Session{
		Method:         MethodGET,
		Headers:        make(map[string]string),
		QueryParams:    make(map[string]string),
		AuthMode:       auth.AuthModeNone,
		APIKeyInHeader: true,
		AWSService:     "execute-api",
	}
}

// Response holds the result of a completed HTTP request.
type Response struct {
	StatusCode     int
	StatusText     string
	Headers        map[string]string
	Body           string
	BodyTruncated  bool // true when body was capped at maxBodyBytes (NFR-09)
	ResponseTimeMs int64
	Error          string // non-empty when the request failed at transport level
}
