//go:build darwin && cgo

package secrets

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// TestKeychainRoundTrip touches the real login Keychain and is therefore
// opt-in. It uses a unique service name and removes the item afterwards.
func TestKeychainRoundTrip(t *testing.T) {
	if os.Getenv("CURE_TEST_KEYCHAIN") == "" {
		t.Skip("set CURE_TEST_KEYCHAIN=1 to test the macOS Keychain")
	}
	service := fmt.Sprintf("com.alexferl.cure.test.%d", time.Now().UnixNano())
	account := "round-trip"
	t.Cleanup(func() { _ = Delete(service, account) })

	if err := Set(service, account, "secret-token"); err != nil {
		t.Fatal(err)
	}
	value, err := Get(service, account)
	if err != nil {
		t.Fatal(err)
	}
	if value != "secret-token" {
		t.Errorf("value = %q", value)
	}
	if err := Delete(service, account); err != nil {
		t.Fatal(err)
	}
	if _, err := Get(service, account); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete, error = %v", err)
	}
}
