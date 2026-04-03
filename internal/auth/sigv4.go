// Package auth defines the authentication strategy interface and implementations.
package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ashprao/callsmith/internal/awsauth"
	"github.com/ashprao/callsmith/internal/diagnostics"
)

// SigV4Auth applies AWS Signature Version 4 to outgoing requests.
// This is the only file in internal/auth/ that imports internal/awsauth.
type SigV4Auth struct {
	profile  string
	region   string
	service  string
	signer   HTTPRequestSigner
	ctx      context.Context
	Captured diagnostics.CapturedRequest // populated after Apply for the debug panel
}

// NewSigV4Auth constructs a SigV4Auth provider.
func NewSigV4Auth(ctx context.Context, profile, region, service string, signer HTTPRequestSigner) *SigV4Auth {
	if service == "" {
		service = "execute-api"
	}
	return &SigV4Auth{
		profile: profile,
		region:  region,
		service: service,
		signer:  signer,
		ctx:     ctx,
	}
}

// Apply resolves credentials and signs req with AWS SigV4.
func (a *SigV4Auth) Apply(req *http.Request) error {
	if a.profile == "" {
		return fmt.Errorf("AWS profile must be selected for SigV4 signing")
	}
	if a.region == "" {
		return fmt.Errorf("AWS region must be specified for SigV4 signing")
	}

	creds, err := awsauth.ResolveCredentials(a.ctx, a.profile)
	if err != nil {
		return fmt.Errorf("AWS credentials: %w", err)
	}

	captured, err := a.signer.Sign(a.ctx, req, creds, a.service, a.region)
	if err != nil {
		return err
	}
	a.Captured = captured
	return nil
}
