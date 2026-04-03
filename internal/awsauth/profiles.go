// Package awsauth provides AWS credential resolution and SigV4 signing for
// Callsmith. This package is imported ONLY by internal/auth/sigv4.go — it
// must not be imported anywhere else in the codebase.
package awsauth

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// EnvironmentSource is the synthetic profile name shown in the UI when
// environment-variable credentials are selected.
const EnvironmentSource = "Environment"

// ListProfiles returns all named profiles discovered from the local AWS config
// and credentials files. The synthetic "Environment" entry is prepended when
// AWS_ACCESS_KEY_ID is set in the environment.
func ListProfiles() ([]string, error) {
	seen := make(map[string]struct{})

	home, err := os.UserHomeDir()
	if err == nil {
		parseProfilesFromFile(filepath.Join(home, ".aws", "config"), true, seen)
		parseProfilesFromFile(filepath.Join(home, ".aws", "credentials"), false, seen)
	}

	var profiles []string
	for name := range seen {
		profiles = append(profiles, name)
	}
	sort.Strings(profiles)

	// Ensure "default" is first if present.
	for i, p := range profiles {
		if p == "default" {
			profiles = append([]string{"default"}, append(profiles[:i], profiles[i+1:]...)...)
			break
		}
	}

	return append(environmentEntry(), profiles...), nil
}

// parseProfilesFromFile reads an AWS INI-style file and adds profile names to seen.
// configFile should be true for ~/.aws/config where profile headers are
// "[profile name]" (except "[default]"); false for ~/.aws/credentials where
// headers are simply "[name]".
func parseProfilesFromFile(path string, configFile bool, seen map[string]struct{}) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
			continue
		}
		section := line[1 : len(line)-1]
		if configFile {
			if section == "default" {
				seen["default"] = struct{}{}
			} else if strings.HasPrefix(section, "profile ") {
				name := strings.TrimPrefix(section, "profile ")
				seen[strings.TrimSpace(name)] = struct{}{}
			}
		} else {
			seen[section] = struct{}{}
		}
	}
}

// environmentEntry returns a slice containing EnvironmentSource if
// AWS_ACCESS_KEY_ID is set, otherwise an empty slice.
func environmentEntry() []string {
	if os.Getenv("AWS_ACCESS_KEY_ID") != "" {
		return []string{EnvironmentSource}
	}
	return nil
}
