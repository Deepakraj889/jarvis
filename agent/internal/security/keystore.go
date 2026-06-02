package security

import (
	"errors"
)

var ErrNotFound = errors.New("key not found in keystore")

type Keystore interface {
	Store(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
	Exists(key string) bool
}

func NewKeystore() Keystore {
	return &windowsDPAPI{}
}

type windowsDPAPI struct{}

func (k *windowsDPAPI) Store(key, value string) error {
	return storeWindows(key, value)
}

func (k *windowsDPAPI) Get(key string) (string, error) {
	return getWindows(key)
}

func (k *windowsDPAPI) Delete(key string) error {
	return deleteWindows(key)
}

func (k *windowsDPAPI) Exists(key string) bool {
	_, err := getWindows(key)
	return err == nil
}
