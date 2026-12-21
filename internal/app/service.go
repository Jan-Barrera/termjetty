package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Jan-Barrera/termjetty/internal/credentials"
	"github.com/Jan-Barrera/termjetty/internal/hosts"
	"github.com/Jan-Barrera/termjetty/internal/sessions"
	"github.com/Jan-Barrera/termjetty/internal/sshclient"
	"github.com/Jan-Barrera/termjetty/internal/version"
)

type Service struct {
	ctx context.Context
	app *application.App

	hosts    *hosts.Service
	sessions *sessions.Manager
	hostKeys *sshclient.HostKeyStore

	credMu      sync.Mutex
	credWaiters map[string]chan credResponse
}

type credResponse struct {
	secret string
	save   bool
	err    error
}

func (s *Service) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	s.ctx = ctx
	return nil
}

func (s *Service) emit(event string, payload any) {
	if s.app != nil {
		s.app.Event.Emit(event, payload)
	}
}

func (s *Service) AppVersion() string {
	return version.Version
}

func (s *Service) ListHosts(query string) ([]hosts.HostDTO, error) {
	return s.hosts.List(s.ctx, query)
}

func (s *Service) GetHost(id string) (hosts.HostDTO, error) {
	return s.hosts.Get(s.ctx, id)
}

func (s *Service) CreateHost(input hosts.HostInput) (hosts.HostDTO, error) {
	return s.hosts.Create(s.ctx, input)
}

func (s *Service) UpdateHost(id string, input hosts.HostInput) (hosts.HostDTO, error) {
	return s.hosts.Update(s.ctx, id, input)
}

func (s *Service) DeleteHost(id string, deleteCredential bool) error {
	return s.hosts.Delete(s.ctx, id, deleteCredential)
}

func (s *Service) ConnectHost(hostID string, cols, rows int) (sessions.SessionDTO, error) {
	id, err := s.sessions.Connect(s.ctx, hostID, cols, rows)
	if err != nil {
		return sessions.SessionDTO{}, err
	}
	for _, sess := range s.sessions.List() {
		if sess.SessionID == id {
			return sess.SessionDTO, nil
		}
	}
	return sessions.SessionDTO{SessionID: id, HostID: hostID, State: string(sessions.StateConnecting), Cols: cols, Rows: rows}, nil
}

func (s *Service) ConnectLocal(cols, rows int) (sessions.SessionDTO, error) {
	id, err := s.sessions.ConnectLocal(cols, rows)
	if err != nil {
		return sessions.SessionDTO{}, err
	}
	for _, sess := range s.sessions.List() {
		if sess.SessionID == id {
			return sess.SessionDTO, nil
		}
	}
	return sessions.SessionDTO{
		SessionID: id,
		HostName:  sessions.LocalSessionLabel,
		State:     string(sessions.StateOpeningPTY),
		Cols:      cols,
		Rows:      rows,
	}, nil
}

func (s *Service) SendInput(sessionID string, encodedBytes string) error {
	data, err := base64.StdEncoding.DecodeString(encodedBytes)
	if err != nil {
		return fmt.Errorf("INVALID_INPUT")
	}
	return s.sessions.Write(s.ctx, sessionID, data)
}

func (s *Service) ResizeSession(sessionID string, cols, rows int) error {
	return s.sessions.Resize(s.ctx, sessionID, cols, rows)
}

func (s *Service) CloseSession(sessionID string) error {
	return s.sessions.Disconnect(s.ctx, sessionID)
}

func (s *Service) ListSessions() []sessions.SessionDTO {
	list := s.sessions.List()
	out := make([]sessions.SessionDTO, len(list))
	for i, s := range list {
		out[i] = s.SessionDTO
	}
	return out
}

func (s *Service) RespondToHostKeyChallenge(challengeID string, decision string) error {
	return s.hostKeys.Respond(challengeID, sshclient.HostKeyDecision(decision))
}

func (s *Service) ProvideCredential(challengeID string, secret string, save bool) error {
	s.credMu.Lock()
	ch, ok := s.credWaiters[challengeID]
	if ok {
		delete(s.credWaiters, challengeID)
	}
	s.credMu.Unlock()
	if !ok {
		return fmt.Errorf("challenge expired")
	}
	select {
	case ch <- credResponse{secret: secret, save: save}:
		return nil
	default:
		return fmt.Errorf("challenge already used")
	}
}

func (s *Service) waitCredential(ch sshclient.CredentialChallenge) (string, bool, error) {
	resp := make(chan credResponse, 1)
	s.credMu.Lock()
	s.credWaiters[ch.ID] = resp
	s.credMu.Unlock()
	s.emit(sessions.EventCredential, ch)
	select {
	case r := <-resp:
		return r.secret, r.save, r.err
	case <-time.After(5 * time.Minute):
		s.credMu.Lock()
		delete(s.credWaiters, ch.ID)
		s.credMu.Unlock()
		return "", false, fmt.Errorf("CREDENTIAL_UNAVAILABLE")
	case <-s.ctx.Done():
		return "", false, s.ctx.Err()
	}
}

func newCredentialResolver(svc *Service, vault credentials.Vault) *sshclient.AuthResolver {
	return &sshclient.AuthResolver{
		Vault:       vault,
		DialTimeout: 10 * time.Second,
		GetPassphrase: func(ch sshclient.CredentialChallenge) (string, bool, error) {
			return svc.waitCredential(ch)
		},
	}
}