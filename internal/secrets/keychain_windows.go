//go:build windows

package secrets

// This file stores secrets in Windows Credential Manager as generic
// credentials. They are encrypted by Windows with the user's logon
// credentials and persist for that user on this machine.

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	credentialTypeGeneric         = 1
	credentialPersistLocalMachine = 2

	// Credential Manager limits the credential blob to 5 * 512 bytes.
	maxCredentialBlobSize = 5 * 512
)

// credentialW mirrors CREDENTIALW from wincred.h.
type credentialW struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        windows.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

var (
	advapi32        = windows.NewLazySystemDLL("advapi32.dll")
	procCredWriteW  = advapi32.NewProc("CredWriteW")
	procCredReadW   = advapi32.NewProc("CredReadW")
	procCredDeleteW = advapi32.NewProc("CredDeleteW")
	procCredFree    = advapi32.NewProc("CredFree")
)

// Available reports whether secure secret storage can be used on this
// platform. It does not touch the credential store.
func Available() bool { return true }

// Set stores or replaces a secret.
func Set(service, account, secret string) error {
	if len(secret) > maxCredentialBlobSize {
		return fmt.Errorf("secret is too large for the Windows Credential Manager (%d bytes, max %d)", len(secret), maxCredentialBlobSize)
	}

	target, err := windows.UTF16PtrFromString(credentialTarget(service, account))
	if err != nil {
		return fmt.Errorf("build credential target: %w", err)
	}
	user, err := windows.UTF16PtrFromString(account)
	if err != nil {
		return fmt.Errorf("build credential user: %w", err)
	}
	blob := []byte(secret)

	credential := credentialW{
		Type:               credentialTypeGeneric,
		TargetName:         target,
		CredentialBlobSize: uint32(len(blob)), //nolint:gosec // Bounded by maxCredentialBlobSize above.
		Persist:            credentialPersistLocalMachine,
		UserName:           user,
	}
	if len(blob) > 0 {
		credential.CredentialBlob = &blob[0]
	}

	ok, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&credential)), 0)
	runtime.KeepAlive(target)
	runtime.KeepAlive(user)
	runtime.KeepAlive(blob)
	if ok == 0 {
		return windowsCredentialError("writing", callErr)
	}
	return nil
}

// Get returns a stored secret, or ErrNotFound.
func Get(service, account string) (string, error) {
	target, err := windows.UTF16PtrFromString(credentialTarget(service, account))
	if err != nil {
		return "", fmt.Errorf("build credential target: %w", err)
	}

	var credential *credentialW
	ok, _, callErr := procCredReadW.Call(
		uintptr(unsafe.Pointer(target)),
		uintptr(credentialTypeGeneric),
		0,
		uintptr(unsafe.Pointer(&credential)),
	)
	runtime.KeepAlive(target)
	if ok == 0 {
		if errors.Is(callErr, windows.ERROR_NOT_FOUND) {
			return "", ErrNotFound
		}
		return "", windowsCredentialError("reading", callErr)
	}
	if credential == nil {
		return "", fmt.Errorf("the Windows Credential Manager returned an empty result")
	}
	defer func() {
		_, _, _ = procCredFree.Call(uintptr(unsafe.Pointer(credential)))
	}()

	size := int(credential.CredentialBlobSize)
	if size > maxCredentialBlobSize {
		return "", fmt.Errorf("the Windows Credential Manager returned an oversized secret (%d bytes)", size)
	}
	if size == 0 || credential.CredentialBlob == nil {
		return "", nil
	}
	blob := unsafe.Slice((*byte)(unsafe.Pointer(credential.CredentialBlob)), size)
	return string(blob), nil
}

// Delete removes a stored secret. A missing item is not an error.
func Delete(service, account string) error {
	target, err := windows.UTF16PtrFromString(credentialTarget(service, account))
	if err != nil {
		return fmt.Errorf("build credential target: %w", err)
	}

	ok, _, callErr := procCredDeleteW.Call(
		uintptr(unsafe.Pointer(target)),
		uintptr(credentialTypeGeneric),
		0,
	)
	runtime.KeepAlive(target)
	if ok == 0 && !errors.Is(callErr, windows.ERROR_NOT_FOUND) {
		return windowsCredentialError("deleting", callErr)
	}
	return nil
}

func credentialTarget(service, account string) string {
	return service + ":" + account
}

func windowsCredentialError(operation string, err error) error {
	if err == nil {
		return fmt.Errorf("the Windows Credential Manager failed while %s the GitHub token", operation)
	}
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return fmt.Errorf("the Windows Credential Manager denied access while %s the GitHub token", operation)
	}
	if errors.Is(err, windows.ERROR_NO_SUCH_LOGON_SESSION) {
		return fmt.Errorf("the Windows Credential Manager is unavailable for this logon session")
	}
	return fmt.Errorf("the Windows Credential Manager failed while %s the GitHub token: %w", operation, err)
}
