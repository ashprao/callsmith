// Package auth defines the authentication strategy interface and implementations.
package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ashprao/callsmith/internal/diagnostics"
	"github.com/aws/aws-sdk-go-v2/aws"
)

// AWSKeysAuth applies AWS Signature Version 4 using explicitly provided
// static credentials (Access Key ID, Secret Access Key, optional Session Token).
// Credentials are held only in memory and are never written to disk.
type AWSKeysAuth struct {
	accessKeyID  string
	secretKey    string
	sessionToken string
	region       string
	service      string
	signer       HTTPRequestSigner
	ctx          context.Context
	Captured     diagnostics.CapturedRequest // populated after Apply for the debug panel
}

// NewAWSKeysAuth constructs an AWSKeysAuth provider.
func NewAWSKeysAuth(ctx context.Context, accessKeyID, secretKey, sessionToken, region, service string, signer HTTPRequestSigner) *AWSKeysAuth {
	if service == "" {
		service = "execute-api"
	}
	return &AWSKeysAuth{
		accessKeyID:  accessKeyID,
		secretKey:    secretKey,
		sessionToken: sessionToken,
		region:       region,
		service:      service,
		signer:       signer,
		ctx:          ctx,
	}
}

// Apply signs req with AWS SigV4 using the provided static credentials.
func (a *AWSKeysAuth) Apply(req *http.Request) error {
	if a.accessKeyID == "" {
		return fmt.Errorf("AWS Access Key ID is required for AWS Keys signing")
	}
	if a.secretKey == "" {
		return fmt.Errorf("AWS Secret Access Key is required for AWS Keys signing")
	}
	if a.region == "" {
		return fmt.Errorf("AWS region must be specified for AWS Keys signing")
	}

	creds := aws.Credentials{
		AccessKeyID:     a.accessKeyID,
		SecretAccessKey: a.secretKey,
		SessionToken:    a.sessionToken,
	}

	captured, err := a.signer.Sign(a.ctx, req, creds, a.service, a.region)
	if err != nil {
		return err
	}
	a.Captured = captured
	return nil
}
