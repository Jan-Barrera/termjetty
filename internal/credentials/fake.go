package credentials

import "fmt"

type FakeVault struct {
	Items map[string]string
}

func (f *FakeVault) Store(ref string, secret string) error {
	if f.Items == nil {
		f.Items = map[string]string{}
	}
	f.Items[ref] = secret
	return nil
}

func (f *FakeVault) Get(ref string) (string, error) {
	if f.Items == nil {
		return "", fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	}
	s, ok := f.Items[ref]
	if !ok {
		return "", fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	}
	return s, nil
}

func (f *FakeVault) Delete(ref string) error {
	delete(f.Items, ref)
	return nil
}