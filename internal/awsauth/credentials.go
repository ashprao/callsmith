// Package awsauth provides AWS credential resolution and SigV4 signing for Callsmith.
package awsauth

import (
	"context"
	"fmt"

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
		return aws.Credentials{}, fmt.Errorf("load AWS config for profile %q: %w", profile, err)
	}

	creds, err := cfg.Credentials.Retrieve(ctx)
	if err != nil {
		return aws.Credentials{}, fmt.Errorf("retrieve credentials for profile %q: %w", profile, err)
	}
	if !creds.HasKeys() {
		return aws.Credentials{}, fmt.Errorf("no credentials found for profile %q", profile)
	}
	return creds, nil
}
