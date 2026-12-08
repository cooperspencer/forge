package ci

import (
	"fmt"
	"strings"
)

// NormalizeSecretName upper-cases a secret name and checks it is usable as an
// environment variable: [A-Z_][A-Z0-9_]*, at most 100 characters, and not in
// the namespace frg sets itself (FRG_*, FORGE_*, CI).
func NormalizeSecretName(name string) (string, error) {
	n := strings.ToUpper(strings.TrimSpace(name))
	if n == "" {
		return "", fmt.Errorf("secret name is required")
	}
	if len(n) > 100 {
		return "", fmt.Errorf("secret name %q is too long (max 100 characters)", name)
	}
	for i, r := range n {
		ok := r == '_' || (r >= 'A' && r <= 'Z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return "", fmt.Errorf("invalid secret name %q: use letters, digits and _, not starting with a digit", name)
		}
	}
	if n == "CI" || strings.HasPrefix(n, "FRG_") || strings.HasPrefix(n, "FORGE_") || strings.HasPrefix(n, "MATRIX_") {
		return "", fmt.Errorf("secret name %q is reserved (CI, FRG_*, FORGE_*, MATRIX_*)", name)
	}
	return n, nil
}

// ValidEnvName checks that name is a valid POSIX environment variable name:
// [A-Za-z_][A-Za-z0-9_]*, at most 256 characters.
func ValidEnvName(name string) error {
	if name == "" {
		return fmt.Errorf("environment variable name is empty")
	}
	if len(name) > 256 {
		return fmt.Errorf("environment variable name %q is too long (max 256 characters)", name)
	}
	for i, r := range name {
		ok := r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return fmt.Errorf("invalid environment variable name %q: use letters, digits and _, not starting with a digit", name)
		}
	}
	return nil
}
