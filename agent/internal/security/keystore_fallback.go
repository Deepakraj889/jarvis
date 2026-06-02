//go:build !windows

package security

func storeWindows(key, value string) error {
	return storeFallback(key, value)
}

func getWindows(key string) (string, error) {
	return getFallback(key)
}

func deleteWindows(key string) error {
	return deleteFallback(key)
}
