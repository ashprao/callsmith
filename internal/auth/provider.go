// Package auth defines the authentication strategy interface and mode constants
// for Callsmith. Each authentication method is a separate implementation of
// AuthProvider; the Application Layer calls provider.Apply(req) without knowing
// the concrete type.
package auth

import (
	"context"
	"net/http"

	"github.com/ashprao/callsmith/internal/diagnostics"
	"github.com/aws/aws-sdk-go-v2/aws"
)

// HTTPRequestSigner abstracts SigV4 HTTP signing so the app layer never needs
// to import internal/awsauth directly. awsauth.Signer satisfies this interface.
type HTTPRequestSigner interface {
	Sign(
		ctx context.Context,
		req *http.Request,
		creds aws.Credentials,
		service, region string,
	) (diagnostics.CapturedRequest, error)
}

// AuthMode is a typed string that identifies which authentication strategy is
// active for a given request.
type AuthMode string

const (
	AuthModeNone    AuthMode = "none"
	AuthModeBasic   AuthMode = "basic"
	AuthModeBearer  AuthMode = "bearer"
	AuthModeAPIKey  AuthMode = "apikey"
	AuthModeSigV4   AuthMode = "sigv4"   // AWS Profile: credentials resolved from named profile
	AuthModeAWSKeys AuthMode = "awskeys" // AWS Keys: explicit Access Key ID / Secret / Token
)

// AllAuthModes is the ordered list used to populate UI selectors.
var AllAuthModes = []AuthMode{
	AuthModeNone,
	AuthModeBasic,
	AuthModeBearer,
	AuthModeAPIKey,
	AuthModeSigV4,
	AuthModeAWSKeys,
}

// AuthModeLabels maps each AuthMode to its human-readable UI label.
var AuthModeLabels = map[AuthMode]string{
	AuthModeNone:    "No Auth",
	AuthModeBasic:   "Basic Auth",
	AuthModeBearer:  "Bearer Token",
	AuthModeAPIKey:  "API Key",
	AuthModeSigV4:   "AWS Profile",
	AuthModeAWSKeys: "AWS Keys",
}

// AuthProvider is the strategy interface implemented by every authentication
// type. Apply decorates req with the appropriate credentials or headers.
// It must not make network calls (no token refresh inside Apply).
type AuthProvider interface {
	Apply(req *http.Request) error
}
