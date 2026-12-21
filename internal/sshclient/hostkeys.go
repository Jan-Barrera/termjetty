package sshclient

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

type HostKeyDecision string

const (
	DecisionTrustOnce HostKeyDecision = "trust_once"
	DecisionTrustSave HostKeyDecision = "trust_save"
	DecisionCancel    HostKeyDecision = "cancel"
)

type HostKeyChallenge struct {
	ID          string `json:"challengeId"`
	Address     string `json:"address"`
	Hostname    string `json:"hostname"`
	KeyType     string `json:"keyType"`
	Fingerprint string `json:"fingerprint"`
	Changed     bool   `json:"changed"`
}

type HostKeyStore struct {
	path string
	mu   sync.Mutex

	pending   map[string]chan HostKeyDecision
	pendingMu sync.Mutex
}

func NewHostKeyStore(path string) *HostKeyStore {
	return &HostKeyStore{
		path:    path,
		pending: map[string]chan HostKeyDecision{},
	}
}

func FingerprintSHA256(key gossh.PublicKey) string {
	sum := sha256.Sum256(key.Marshal())
	return "SHA256:" + base64.StdEncoding.EncodeToString(sum[:])
}

func (s *HostKeyStore) Callback(challengeFn func(HostKeyChallenge)) gossh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key gossh.PublicKey) error {
		addr := remote.String()
		challengeID := fmt.Sprintf("%s-%s", hostname, FingerprintSHA256(key))

		kh, err := knownhosts.New(s.path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if kh != nil {
			err = kh(hostname, remote, key)
			if err == nil {
				return nil
			}
			var kerr *knownhosts.KeyError
			if errors.As(err, &kerr) && len(kerr.Want) > 0 {
				ch := HostKeyChallenge{
					ID:          challengeID,
					Address:     addr,
					Hostname:    hostname,
					KeyType:     key.Type(),
					Fingerprint: FingerprintSHA256(key),
					Changed:     true,
				}
				decision := s.waitDecision(challengeID, ch, challengeFn)
				return s.applyDecision(hostname, remote, key, decision, true)
			}
		}

		ch := HostKeyChallenge{
			ID:          challengeID,
			Address:     addr,
			Hostname:    hostname,
			KeyType:     key.Type(),
			Fingerprint: FingerprintSHA256(key),
			Changed:     false,
		}
		decision := s.waitDecision(challengeID, ch, challengeFn)
		return s.applyDecision(hostname, remote, key, decision, false)
	}
}

func (s *HostKeyStore) waitDecision(id string, ch HostKeyChallenge, challengeFn func(HostKeyChallenge)) HostKeyDecision {
	challengeFn(ch)
	resp := make(chan HostKeyDecision, 1)
	s.pendingMu.Lock()
	s.pending[id] = resp
	s.pendingMu.Unlock()
	defer func() {
		s.pendingMu.Lock()
		delete(s.pending, id)
		s.pendingMu.Unlock()
	}()
	decision := <-resp
	return decision
}

func (s *HostKeyStore) Respond(challengeID string, decision HostKeyDecision) error {
	s.pendingMu.Lock()
	ch, ok := s.pending[challengeID]
	s.pendingMu.Unlock()
	if !ok {
		return fmt.Errorf("challenge expired")
	}
	select {
	case ch <- decision:
		return nil
	default:
		return fmt.Errorf("challenge already used")
	}
}

func (s *HostKeyStore) applyDecision(hostname string, remote net.Addr, key gossh.PublicKey, decision HostKeyDecision, changed bool) error {
	switch decision {
	case DecisionTrustSave:
		if err := s.appendKnownHost(hostname, remote, key); err != nil {
			return err
		}
		return nil
	case DecisionTrustOnce:
		return nil
	case DecisionCancel, "":
		if changed {
			return fmt.Errorf("HOST_KEY_CHANGED")
		}
		return fmt.Errorf("HOST_KEY_UNKNOWN")
	default:
		return fmt.Errorf("HOST_KEY_UNKNOWN")
	}
}

func (s *HostKeyStore) appendKnownHost(hostname string, remote net.Addr, key gossh.PublicKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(dirOf(s.path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	addrs := []string{hostname, knownhosts.Normalize(remote.String())}
	line := knownhosts.Line(addrs, key)
	_, err = f.WriteString(line + "\n")
	return err
}

func dirOf(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[:i]
		}
	}
	return "."
}