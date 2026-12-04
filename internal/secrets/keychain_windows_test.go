//go:build windows

package secrets

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
	"unsafe"
)

// TestCredentialLayout checks the in-memory layout against CREDENTIALW from
// wincred.h. pointersz decides which layout applies.
func TestCredentialLayout(t *testing.T) {
	type field struct {
		name string
		got  uintptr
		want uintptr
	}

	pointer4 := unsafe.Sizeof(uintptr(0)) == 4
	wantSize := uintptr(80)
	fields := []field{
		{"Flags", unsafe.Offsetof(credentialW{}.Flags), 0},
		{"Type", unsafe.Offsetof(credentialW{}.Type), 4},
		{"TargetName", unsafe.Offsetof(credentialW{}.TargetName), 8},
		{"Comment", unsafe.Offsetof(credentialW{}.Comment), 16},
		{"LastWritten", unsafe.Offsetof(credentialW{}.LastWritten), 24},
		{"CredentialBlobSize", unsafe.Offsetof(credentialW{}.CredentialBlobSize), 32},
		{"CredentialBlob", unsafe.Offsetof(credentialW{}.CredentialBlob), 40},
		{"Persist", unsafe.Offsetof(credentialW{}.Persist), 48},
		{"AttributeCount", unsafe.Offsetof(credentialW{}.AttributeCount), 52},
		{"Attributes", unsafe.Offsetof(credentialW{}.Attributes), 56},
		{"TargetAlias", unsafe.Offsetof(credentialW{}.TargetAlias), 64},
		{"UserName", unsafe.Offsetof(credentialW{}.UserName), 72},
	}
	if pointer4 {
		wantSize = 52
		fields = []field{
			{"Flags", unsafe.Offsetof(credentialW{}.Flags), 0},
			{"Type", unsafe.Offsetof(credentialW{}.Type), 4},
			{"TargetName", unsafe.Offsetof(credentialW{}.TargetName), 8},
			{"Comment", unsafe.Offsetof(credentialW{}.Comment), 12},
			{"LastWritten", unsafe.Offsetof(credentialW{}.LastWritten), 16},
			{"CredentialBlobSize", unsafe.Offsetof(credentialW{}.CredentialBlobSize), 24},
			{"CredentialBlob", unsafe.Offsetof(credentialW{}.CredentialBlob), 28},
			{"Persist", unsafe.Offsetof(credentialW{}.Persist), 32},
			{"AttributeCount", unsafe.Offsetof(credentialW{}.AttributeCount), 36},
			{"Attributes", unsafe.Offsetof(credentialW{}.Attributes), 40},
			{"TargetAlias", unsafe.Offsetof(credentialW{}.TargetAlias), 44},
			{"UserName", unsafe.Offsetof(credentialW{}.UserName), 48},
		}
	}

	if got := unsafe.Sizeof(credentialW{}); got != wantSize {
		t.Errorf("credentialW size = %d, want %d", got, wantSize)
	}
	for _, field := range fields {
		if field.got != field.want {
			t.Errorf("credentialW.%s offset = %d, want %d", field.name, field.got, field.want)
		}
	}
}

// TestCredentialRoundTrip touches Windows Credential Manager and is therefore
// opt-in. It uses a unique service name and removes the item afterwards.
func TestCredentialRoundTrip(t *testing.T) {
	if os.Getenv("CURE_TEST_WINDOWS_CREDENTIALS") == "" {
		t.Skip("set CURE_TEST_WINDOWS_CREDENTIALS=1 to test Windows Credential Manager")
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

	if err := Set(service, account, "replacement-token"); err != nil {
		t.Fatal(err)
	}
	value, err = Get(service, account)
	if err != nil {
		t.Fatal(err)
	}
	if value != "replacement-token" {
		t.Errorf("replacement value = %q", value)
	}

	if err := Delete(service, account); err != nil {
		t.Fatal(err)
	}
	if _, err := Get(service, account); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete, error = %v", err)
	}
}

func TestCredentialTarget(t *testing.T) {
	if got, want := credentialTarget("com.alexferl.cure", "github"), "com.alexferl.cure:github"; got != want {
		t.Errorf("credentialTarget = %q, want %q", got, want)
	}
}
