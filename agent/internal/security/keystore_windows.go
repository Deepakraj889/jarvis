//go:build windows

package security

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	crypt32                = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData   = crypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procLocalFree          = kernel32.NewProc("LocalFree")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

func localFree(ptr *byte) {
	if ptr != nil {
		procLocalFree.Call(uintptr(unsafe.Pointer(ptr)))
	}
}

func storeWindows(key, value string) error {
	blob, err := stringToBlob(value)
	if err != nil {
		return fmt.Errorf("convert value: %w", err)
	}
	defer localFree(blob.pbData)

	entropy, err := stringToBlob("jarvis-" + key)
	if err != nil {
		return fmt.Errorf("convert entropy: %w", err)
	}
	defer localFree(entropy.pbData)

	var outBlob dataBlob
	ret, _, _ := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&blob)),
		0,
		uintptr(unsafe.Pointer(&entropy)),
		0, 0, 0,
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if ret == 0 {
		return fmt.Errorf("CryptProtectData failed for key %q", key)
	}
	defer localFree(outBlob.pbData)

	encrypted := blobToString(outBlob)
	return storeFallback(key, encrypted)
}

func getWindows(key string) (string, error) {
	encrypted, err := getFallback(key)
	if err != nil {
		return "", err
	}

	blob, err := stringToBlob(encrypted)
	if err != nil {
		return "", fmt.Errorf("convert encrypted: %w", err)
	}
	defer localFree(blob.pbData)

	entropy, err := stringToBlob("jarvis-" + key)
	if err != nil {
		return "", fmt.Errorf("convert entropy: %w", err)
	}
	defer localFree(entropy.pbData)

	var outBlob dataBlob
	ret, _, _ := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&blob)),
		0,
		uintptr(unsafe.Pointer(&entropy)),
		0, 0, 0,
		uintptr(unsafe.Pointer(&outBlob)),
	)
	if ret == 0 {
		return "", ErrNotFound
	}
	defer localFree(outBlob.pbData)

	return blobToString(outBlob), nil
}

func deleteWindows(key string) error {
	return deleteFallback(key)
}

func stringToBlob(s string) (dataBlob, error) {
	if s == "" {
		return dataBlob{}, nil
	}
	b := append([]byte(s), 0)
	return dataBlob{
		cbData: uint32(len(b)),
		pbData: &b[0],
	}, nil
}

func blobToString(b dataBlob) string {
	if b.cbData == 0 {
		return ""
	}
	return string(unsafe.Slice(b.pbData, b.cbData-1))
}
