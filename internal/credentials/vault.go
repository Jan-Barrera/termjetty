package credentials

import "fmt"

// Vault stores secrets outside SQLite (Keychain on macOS).
type Vault interface {
	Store(ref string, secret string) error
	Get(ref string) (string, error)
	Delete(ref string) error
}

func NewRef(hostID string) string {
	return "host-" + hostID
}

func WrapKeychainErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("KEYCHAIN_DENIED: %w", err)
}