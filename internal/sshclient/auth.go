package sshclient

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/Jan-Barrera/termjetty/internal/credentials"
	"github.com/Jan-Barrera/termjetty/internal/hosts"
)

type CredentialChallenge struct {
	ID       string `json:"challengeId"`
	HostID   string `json:"hostId"`
	Kind     string `json:"kind"`
	Message  string `json:"message"`
	CanSave  bool   `json:"canSave"`
}

type AuthResolver struct {
	Vault         credentials.Vault
	GetPassphrase func(ch CredentialChallenge) (secret string, save bool, err error)
	DialTimeout   time.Duration
}

func (a *AuthResolver) Config(h hosts.Host, hostKey gossh.HostKeyCallback) (*gossh.ClientConfig, error) {
	methods, err := a.authMethods(h)
	if err != nil {
		return nil, err
	}
	timeout := a.DialTimeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &gossh.ClientConfig{
		User:            hosts.EffectiveUsername(h),
		Auth:            methods,
		HostKeyCallback: hostKey,
		Timeout:         timeout,
	}, nil
}

func (a *AuthResolver) authMethods(h hosts.Host) ([]gossh.AuthMethod, error) {
	switch h.AuthMethod {
	case hosts.AuthPassword:
		methods, err := a.publicKeyMethods()
		if err == nil && len(methods) > 0 {
			if pass, perr := a.storedPassword(h); perr == nil && pass != "" {
				return append([]gossh.AuthMethod{gossh.Password(pass)}, methods...), nil
			}
			return methods, nil
		}
		pass, err := a.promptPassword(h)
		if err != nil {
			return nil, err
		}
		return []gossh.AuthMethod{gossh.Password(pass)}, nil
	case hosts.AuthAgent:
		return a.publicKeyMethods()
	case hosts.AuthPrivateKey:
		if h.PrivateKeyPath == nil || *h.PrivateKeyPath == "" {
			return nil, fmt.Errorf("INVALID_HOST: private key path required")
		}
		signer, err := a.signerFromFile(h)
		if err != nil {
			return nil, err
		}
		return []gossh.AuthMethod{gossh.PublicKeys(signer)}, nil
	default:
		return nil, fmt.Errorf("INVALID_HOST")
	}
}

func (a *AuthResolver) storedPassword(h hosts.Host) (string, error) {
	if h.CredentialRef != nil {
		return a.Vault.Get(*h.CredentialRef)
	}
	return "", fmt.Errorf("CREDENTIAL_UNAVAILABLE")
}

func (a *AuthResolver) promptPassword(h hosts.Host) (string, error) {
	if pass, err := a.storedPassword(h); err == nil && pass != "" {
		return pass, nil
	}
	if a.GetPassphrase == nil {
		return "", fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	}
	secret, save, err := a.GetPassphrase(CredentialChallenge{
		ID:      "cred-" + h.ID,
		HostID:  h.ID,
		Kind:    "password",
		Message: "Enter SSH password",
		CanSave: true,
	})
	if err != nil {
		return "", err
	}
	if save && secret != "" {
		ref := credentials.NewRef(h.ID)
		if err := a.Vault.Store(ref, secret); err != nil {
			return "", err
		}
	}
	return secret, nil
}

func (a *AuthResolver) signerFromFile(h hosts.Host) (gossh.Signer, error) {
	path := filepath.Clean(*h.PrivateKeyPath)
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("INVALID_HOST: key file: %w", err)
	}
	if info.Mode()&0o077 != 0 {
		return nil, fmt.Errorf("INVALID_HOST: private key permissions too open")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pass, _ := a.keyPassphrase(h)
	if pass != "" {
		signer, err := gossh.ParsePrivateKeyWithPassphrase(data, []byte(pass))
		if err != nil {
			return nil, fmt.Errorf("AUTH_FAILED: %w", err)
		}
		return signer, nil
	}
	signer, err := gossh.ParsePrivateKey(data)
	if err == nil {
		return signer, nil
	}
	if a.GetPassphrase == nil {
		return nil, fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	}
	secret, save, perr := a.GetPassphrase(CredentialChallenge{
		ID:      "keypass-" + h.ID,
		HostID:  h.ID,
		Kind:    "passphrase",
		Message: "Enter private key passphrase",
		CanSave: true,
	})
	if perr != nil {
		return nil, perr
	}
	signer, err = gossh.ParsePrivateKeyWithPassphrase(data, []byte(secret))
	if err != nil {
		return nil, fmt.Errorf("AUTH_FAILED: %w", err)
	}
	if save && secret != "" {
		ref := credentials.NewRef(h.ID + "-keypass")
		_ = a.Vault.Store(ref, secret)
	}
	return signer, nil
}

func (a *AuthResolver) keyPassphrase(h hosts.Host) (string, error) {
	ref := credentials.NewRef(h.ID + "-keypass")
	if h.CredentialRef != nil {
		if s, err := a.Vault.Get(*h.CredentialRef); err == nil {
			return s, nil
		}
	}
	return a.Vault.Get(ref)
}

func (a *AuthResolver) publicKeyMethods() ([]gossh.AuthMethod, error) {
	var methods []gossh.AuthMethod
	if m, err := agentAuth(); err == nil {
		methods = append(methods, m)
	}
	if signers, err := defaultIdentitySigners(); err == nil && len(signers) > 0 {
		methods = append(methods, gossh.PublicKeys(signers...))
	}
	if len(methods) == 0 {
		return nil, fmt.Errorf("CREDENTIAL_UNAVAILABLE: no SSH agent or default keys in ~/.ssh")
	}
	return methods, nil
}

func defaultIdentitySigners() ([]gossh.Signer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	names := []string{"id_ed25519", "id_rsa", "id_ecdsa"}
	var signers []gossh.Signer
	for _, name := range names {
		path := filepath.Join(home, ".ssh", name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		signer, err := gossh.ParsePrivateKey(data)
		if err != nil {
			continue
		}
		signers = append(signers, signer)
	}
	return signers, nil
}

func agentAuth() (gossh.AuthMethod, error) {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, fmt.Errorf("SSH_AUTH_SOCK not set")
	}
	conn, err := net.Dial("unix", sock)
	if err != nil {
		return nil, err
	}
	return gossh.PublicKeysCallback(agent.NewClient(conn).Signers), nil
}

func Dial(addr string, cfg *gossh.ClientConfig) (*gossh.Client, error) {
	client, err := gossh.Dial("tcp", addr, cfg)
	if err != nil {
		return nil, classifyDialErr(err)
	}
	return client, nil
}

func classifyDialErr(err error) error {
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		return fmt.Errorf("DIAL_TIMEOUT: %w", err)
	}
	return fmt.Errorf("SSH_HANDSHAKE_FAILED: %w", err)
}