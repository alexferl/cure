//go:build darwin && cgo

package secrets

// This file uses the Security framework directly instead of the `security`
// command so the token never appears in a process argument list.

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation

#include <stdlib.h>
#include <string.h>
#include <Security/Security.h>

static CFStringRef cure_string(const char *value) {
	return CFStringCreateWithCString(kCFAllocatorDefault, value, kCFStringEncodingUTF8);
}

static CFMutableDictionaryRef cure_query(const char *service, const char *account) {
	CFMutableDictionaryRef query = CFDictionaryCreateMutable(
		kCFAllocatorDefault, 0,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFStringRef serviceRef = cure_string(service);
	CFStringRef accountRef = cure_string(account);
	CFDictionarySetValue(query, kSecClass, kSecClassGenericPassword);
	CFDictionarySetValue(query, kSecAttrService, serviceRef);
	CFDictionarySetValue(query, kSecAttrAccount, accountRef);
	CFRelease(serviceRef);
	CFRelease(accountRef);
	return query;
}

static int cure_keychain_set(const char *service, const char *account, const void *data, long length) {
	CFMutableDictionaryRef query = cure_query(service, account);
	CFDataRef secret = CFDataCreate(kCFAllocatorDefault, (const UInt8 *)data, (CFIndex)length);
	CFDictionarySetValue(query, kSecValueData, secret);

	OSStatus status = SecItemAdd(query, NULL);
	if (status == errSecDuplicateItem) {
		CFMutableDictionaryRef changes = CFDictionaryCreateMutable(
			kCFAllocatorDefault, 0,
			&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
		CFDictionarySetValue(changes, kSecValueData, secret);
		status = SecItemUpdate(query, changes);
		CFRelease(changes);
	}

	CFRelease(secret);
	CFRelease(query);
	return (int)status;
}

static int cure_keychain_get(const char *service, const char *account, void **out, long *outLength) {
	CFMutableDictionaryRef query = cure_query(service, account);
	CFDictionarySetValue(query, kSecReturnData, kCFBooleanTrue);
	CFDictionarySetValue(query, kSecMatchLimit, kSecMatchLimitOne);

	CFTypeRef result = NULL;
	OSStatus status = SecItemCopyMatching(query, &result);
	CFRelease(query);
	if (status != errSecSuccess) {
		return (int)status;
	}

	CFDataRef data = (CFDataRef)result;
	CFIndex length = CFDataGetLength(data);
	void *copy = malloc((size_t)length + 1);
	if (copy == NULL) {
		CFRelease(data);
		return (int)errSecAllocate;
	}
	memcpy(copy, CFDataGetBytePtr(data), (size_t)length);
	((char *)copy)[length] = '\0';
	*out = copy;
	*outLength = (long)length;
	CFRelease(data);
	return (int)errSecSuccess;
}

static int cure_keychain_delete(const char *service, const char *account) {
	CFMutableDictionaryRef query = cure_query(service, account);
	OSStatus status = SecItemDelete(query);
	CFRelease(query);
	return (int)status;
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Available reports whether secure secret storage can be used on this
// platform. It does not touch the Keychain, so it never prompts for access.
func Available() bool { return true }

const (
	errSecSuccess      = 0
	errSecItemNotFound = -25300
	errSecAuthFailed   = -25293
	errSecInteraction  = -25308
	errSecAllocate     = -108
)

// Set stores or replaces a secret.
func Set(service, account, secret string) error {
	cService := C.CString(service)
	defer C.free(unsafe.Pointer(cService))
	cAccount := C.CString(account)
	defer C.free(unsafe.Pointer(cAccount))

	data := C.CBytes([]byte(secret))
	defer C.free(data)
	status := C.cure_keychain_set(cService, cAccount, data, C.long(len(secret)))
	if status != errSecSuccess {
		return keychainError(status)
	}
	return nil
}

// Get returns a stored secret, or ErrNotFound.
func Get(service, account string) (string, error) {
	cService := C.CString(service)
	defer C.free(unsafe.Pointer(cService))
	cAccount := C.CString(account)
	defer C.free(unsafe.Pointer(cAccount))

	var out unsafe.Pointer
	var length C.long
	status := C.cure_keychain_get(cService, cAccount, &out, &length)
	if status == errSecItemNotFound {
		return "", ErrNotFound
	}
	if status != errSecSuccess {
		return "", keychainError(status)
	}
	defer C.free(out)
	return C.GoStringN((*C.char)(out), C.int(length)), nil
}

// Delete removes a stored secret. A missing item is not an error.
func Delete(service, account string) error {
	cService := C.CString(service)
	defer C.free(unsafe.Pointer(cService))
	cAccount := C.CString(account)
	defer C.free(unsafe.Pointer(cAccount))

	status := C.cure_keychain_delete(cService, cAccount)
	if status == errSecSuccess || status == errSecItemNotFound {
		return nil
	}
	return keychainError(status)
}

func keychainError(status C.int) error {
	switch int(status) {
	case errSecAuthFailed:
		return fmt.Errorf("the macOS Keychain rejected access to the GitHub token")
	case errSecInteraction:
		return fmt.Errorf("the macOS Keychain is locked; unlock it and try again")
	case errSecAllocate:
		return fmt.Errorf("the macOS Keychain ran out of memory")
	default:
		return fmt.Errorf("macOS Keychain error %d", int(status))
	}
}
