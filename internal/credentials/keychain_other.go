//go:build !darwin

package credentials

import (
	"fmt"
	"sync"
)

// memoryVault is used on non-macOS platforms for development only.
type memoryVault struct {
	mu    sync.Mutex
	items map[string]string
}

func NewVault() Vault {
	return &memoryVault{items: map[string]string{}}
}

func (m *memoryVault) Store(ref string, secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[ref] = secret
	return nil
}

func (m *memoryVault) Get(ref string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.items[ref]
	if !ok {
		return "", fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	}
	return s, nil
}

func (m *memoryVault) Delete(ref string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, ref)
	return nil
}