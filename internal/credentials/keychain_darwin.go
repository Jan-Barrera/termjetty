//go:build darwin

package credentials

import (
	"github.com/zalando/go-keyring"

	"github.com/Jan-Barrera/termjetty/internal/config"
)

type KeychainVault struct{}

func NewVault() Vault {
	return &KeychainVault{}
}

func (k *KeychainVault) Store(ref string, secret string) error {
	err := keyring.Set(config.ServiceName, ref, secret)
	return WrapKeychainErr(err)
}

func (k *KeychainVault) Get(ref string) (string, error) {
	s, err := keyring.Get(config.ServiceName, ref)
	return s, WrapKeychainErr(err)
}

func (k *KeychainVault) Delete(ref string) error {
	err := keyring.Delete(config.ServiceName, ref)
	return WrapKeychainErr(err)
}