// Package diagnostics provides request capture and sensitive-value masking for Callsmith.
package diagnostics

// MaskSecretKey always returns **** regardless of input. The secret access key
// must never appear in any log, debug panel, or user-visible surface.
func MaskSecretKey(_ string) string {
	return "****"
}

// MaskSessionToken always returns **** regardless of input.
func MaskSessionToken(_ string) string {
	return "****"
}

// MaskAccessKeyID returns a partially visible access key ID: the first 4
// characters, followed by ****, followed by the last 4 characters.
// If the input is shorter than 8 characters it is masked entirely.
func MaskAccessKeyID(id string) string {
	if len(id) < 8 {
		return "****"
	}
	return id[:4] + "****" + id[len(id)-4:]
}
