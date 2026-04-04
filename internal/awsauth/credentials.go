// Package awsauth provides AWS credential resolution and SigV4 signing for Callsmith.
package awsauth

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
)

// ResolveCredentials lazily resolves AWS credentials for the given profile name
// at request time. For the EnvironmentSource synthetic profile it loads with no
// profile override, allowing the standard credential chain (env vars first).
// Returns a descriptive error when credentials are missing or expired.
func ResolveCredentials(ctx context.Context, profile string) (aws.Credentials, error) {
	var (
		cfg aws.Config
		err error
	)

	if profile == EnvironmentSource {
		cfg, err = awsconfig.LoadDefaultConfig(ctx)
	} else {
		cfg, err = awsconfig.LoadDefaultConfig(ctx,
			awsconfig.WithSharedConfigProfile(profile),
		)
	}
	if err != nil {
		return aws.Credentials{}, friendlyCredentialError(profile, err)
	}

	creds, err := cfg.Credentials.Retrieve(ctx)
	if err != nil {
		return aws.Credentials{}, friendlyCredentialError(profile, err)
	}
	if !creds.HasKeys() {
		return aws.Credentials{}, fmt.Errorf("no AWS credentials found for profile %q — check your AWS configuration", profile)
	}
	return creds, nil
}

// friendlyCredentialError translates raw AWS SDK credential errors into
// actionable user-facing messages. Unknown errors are returned unchanged.
func friendlyCredentialError(profile string, err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "SSO session has expired") ||
		strings.Contains(msg, "failed to refresh cached credentials"):
		return fmt.Errorf("AWS SSO session expired for profile %q — run: aws sso login --profile %s", profile, profile)
	case strings.Contains(msg, "no SSO token found") ||
		strings.Contains(msg, "failed to load SSO token"):
		return fmt.Errorf("no active AWS SSO session for profile %q — run: aws sso login --profile %s", profile, profile)
	case strings.Contains(msg, "failed to get shared config profile"):
		return fmt.Errorf("AWS profile %q was not found — check that it is defined in ~/.aws/config", profile)
	case strings.Contains(msg, "ExpiredToken"):
		return fmt.Errorf("AWS temporary credentials for profile %q have expired — refresh them and try again", profile)
	default:
		return err
	}
}
