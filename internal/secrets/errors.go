// Package secrets stores Cure's GitHub token in the platform credential store:
// the macOS Keychain on macOS and Windows Credential Manager on Windows.
package secrets

import "errors"

// ErrNotFound reports that no secret is stored for the service and account.
var ErrNotFound = errors.New("secret not found")

// ErrUnsupported reports that secure secret storage is unavailable.
var ErrUnsupported = errors.New("secure secret storage is not available")
