//go:build (!darwin && !windows) || (darwin && !cgo)

package secrets

// Available reports whether secure secret storage can be used on this
// platform. It does not touch the credential store.
func Available() bool { return false }

// Set reports that secure secret storage is unavailable.
func Set(service, account, secret string) error {
	return ErrUnsupported
}

// Get reports that secure secret storage is unavailable.
func Get(service, account string) (string, error) {
	return "", ErrUnsupported
}

// Delete reports that secure secret storage is unavailable.
func Delete(service, account string) error {
	return ErrUnsupported
}
