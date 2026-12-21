package sessions

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Jan-Barrera/termjetty/internal/hosts"
	"github.com/Jan-Barrera/termjetty/internal/localshell"
	"github.com/Jan-Barrera/termjetty/internal/sshclient"
)

const LocalSessionLabel = "Local"

type SessionState string

const (
	StateCreated             SessionState = "created"
	StateConnecting          SessionState = "connecting"
	StateVerifyingHostKey    SessionState = "verifying_host_key"
	StateAuthenticating      SessionState = "authenticating"
	StateOpeningPTY          SessionState = "opening_pty"
	StateConnected           SessionState = "connected"
	StateDisconnecting       SessionState = "disconnecting"
	StateClosed              SessionState = "closed"
	StateFailed              SessionState = "failed"
)

type SessionDTO struct {
	SessionID  string `json:"sessionId"`
	HostID     string `json:"hostId"`
	HostName   string `json:"hostName"`
	State      string `json:"state"`
	Cols       int    `json:"cols"`
	Rows       int    `json:"rows"`
	Error      string `json:"error,omitempty"`
}

type SessionInfo struct {
	SessionDTO
}

type Emitter func(event string, payload any)

type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*session
	hostRepo HostLookup
	auth     *sshclient.AuthResolver
	hostKeys *sshclient.HostKeyStore
	emit     Emitter

	dialTimeout time.Duration
	frameDelay  time.Duration
}

type HostLookup interface {
	Get(ctx context.Context, id string) (hosts.Host, error)
}

type shellSession interface {
	Write(data []byte) error
	Resize(cols, rows int) error
	Close() error
	OutputReader() io.Reader
	ErrReader() io.Reader
	Wait() error
}

type session struct {
	info    SessionDTO
	cancel  context.CancelFunc
	pty     shellSession
	writeMu sync.Mutex
}

func NewManager(hostRepo HostLookup, auth *sshclient.AuthResolver, hostKeys *sshclient.HostKeyStore, emit Emitter) *Manager {
	return &Manager{
		sessions:    map[string]*session{},
		hostRepo:    hostRepo,
		auth:        auth,
		hostKeys:    hostKeys,
		emit:        emit,
		dialTimeout: 10 * time.Second,
		frameDelay:  12 * time.Millisecond,
	}
}

func (m *Manager) List() []SessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]SessionInfo, 0, len(m.sessions))
	for _, s := range m.sessions {
		out = append(out, SessionInfo{SessionDTO: s.info})
	}
	return out
}

func (m *Manager) Connect(ctx context.Context, hostID string, cols, rows int) (string, error) {
	host, err := m.hostRepo.Get(ctx, hostID)
	if err != nil {
		return "", err
	}
	id := uuid.NewString()
	sessCtx, cancel := context.WithCancel(context.Background())
	s := &session{
		info: SessionDTO{
			SessionID: id,
			HostID:    hostID,
			HostName:  host.Name,
			State:     string(StateConnecting),
			Cols:      cols,
			Rows:      rows,
		},
	}
	s.cancel = cancel
	m.mu.Lock()
	m.sessions[id] = s
	m.mu.Unlock()
	m.emitState(id, StateConnecting, "")
	go m.run(sessCtx, s, host)
	return id, nil
}

func (m *Manager) ConnectLocal(cols, rows int) (string, error) {
	id := uuid.NewString()
	sessCtx, cancel := context.WithCancel(context.Background())
	s := &session{
		info: SessionDTO{
			SessionID: id,
			HostName:  LocalSessionLabel,
			State:     string(StateOpeningPTY),
			Cols:      cols,
			Rows:      rows,
		},
	}
	s.cancel = cancel
	m.mu.Lock()
	m.sessions[id] = s
	m.mu.Unlock()
	go m.runLocal(sessCtx, s)
	return id, nil
}

func (m *Manager) runLocal(ctx context.Context, s *session) {
	defer m.cleanup(s.info.SessionID)

	pty, err := localshell.Open(s.info.Cols, s.info.Rows)
	if err != nil {
		m.fail(s.info.SessionID, err)
		return
	}
	s.pty = pty
	m.setState(s.info.SessionID, StateConnected, "")

	go m.pumpOutput(ctx, s, pty.OutputReader())
	stderr := pty.ErrReader()
	if stderr != nil {
		go m.pumpOutput(ctx, s, stderr)
	}

	waitErr := make(chan error, 1)
	go func() { waitErr <- pty.Wait() }()

	select {
	case <-ctx.Done():
		_ = pty.Close()
	case err := <-waitErr:
		if err != nil && !strings.Contains(err.Error(), "EOF") {
			m.emit(EventError, ErrorEvent{SessionID: s.info.SessionID, Code: "SHELL_EXIT", Message: err.Error()})
		}
		m.setState(s.info.SessionID, StateClosed, "")
		m.emit(EventExit, StateEvent{SessionID: s.info.SessionID, State: string(StateClosed)})
	}
}

func (m *Manager) run(ctx context.Context, s *session, host hosts.Host) {
	defer m.cleanup(s.info.SessionID)

	addr := net.JoinHostPort(host.Address, fmt.Sprintf("%d", host.Port))
	hostKey := m.hostKeys.Callback(func(ch sshclient.HostKeyChallenge) {
		m.setState(s.info.SessionID, StateVerifyingHostKey, "")
		m.emit(EventHostKey, ch)
	})
	m.auth.DialTimeout = m.dialTimeout

	m.setState(s.info.SessionID, StateAuthenticating, "")
	cfg, err := m.auth.Config(host, hostKey)
	if err != nil {
		m.fail(s.info.SessionID, err)
		return
	}
	client, err := sshclient.Dial(addr, cfg)
	if err != nil {
		m.fail(s.info.SessionID, err)
		return
	}

	m.setState(s.info.SessionID, StateOpeningPTY, "")
	pty, err := sshclient.OpenShell(client, s.info.Cols, s.info.Rows)
	if err != nil {
		_ = client.Close()
		m.fail(s.info.SessionID, err)
		return
	}
	s.pty = pty
	m.setState(s.info.SessionID, StateConnected, "")

	go m.pumpOutput(ctx, s, pty.OutputReader())
	go m.pumpOutput(ctx, s, pty.ErrReader())

	waitErr := make(chan error, 1)
	go func() { waitErr <- pty.Wait() }()

	select {
	case <-ctx.Done():
		_ = pty.Close()
	case err := <-waitErr:
		if err != nil && !strings.Contains(err.Error(), "EOF") {
			m.emit(EventError, ErrorEvent{SessionID: s.info.SessionID, Code: "NETWORK_DISCONNECTED", Message: err.Error()})
		}
		m.setState(s.info.SessionID, StateClosed, "")
		m.emit(EventExit, StateEvent{SessionID: s.info.SessionID, State: string(StateClosed)})
	}
}

func (m *Manager) pumpOutput(ctx context.Context, s *session, r io.Reader) {
	type chunk struct {
		data []byte
		err  error
	}
	readCh := make(chan chunk)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			var data []byte
			if n > 0 {
				data = make([]byte, n)
				copy(data, buf[:n])
			}
			select {
			case <-ctx.Done():
				return
			case readCh <- chunk{data: data, err: err}:
				if err != nil {
					return
				}
			}
		}
	}()

	var batch []byte
	ticker := time.NewTicker(m.frameDelay)
	defer ticker.Stop()
	flush := func() {
		if len(batch) == 0 {
			return
		}
		m.emit(EventOutput, OutputEvent{
			SessionID: s.info.SessionID,
			Data:      base64.StdEncoding.EncodeToString(batch),
		})
		batch = nil
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case <-ticker.C:
			flush()
		case c := <-readCh:
			if len(c.data) > 0 {
				batch = append(batch, c.data...)
				if len(batch) > 32*1024 {
					flush()
				}
			}
			if c.err != nil {
				flush()
				return
			}
		}
	}
}

func (m *Manager) Write(ctx context.Context, sessionID string, data []byte) error {
	m.mu.RLock()
	s, ok := m.sessions[sessionID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("SESSION_CLOSED")
	}
	if s.pty == nil {
		return fmt.Errorf("SESSION_CLOSED")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	return s.pty.Write(data)
}

func (m *Manager) Resize(ctx context.Context, sessionID string, cols, rows int) error {
	m.mu.RLock()
	s, ok := m.sessions[sessionID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("SESSION_CLOSED")
	}
	s.info.Cols = cols
	s.info.Rows = rows
	if s.pty == nil {
		return nil
	}
	return s.pty.Resize(cols, rows)
}

func (m *Manager) Disconnect(ctx context.Context, sessionID string) error {
	m.mu.Lock()
	s, ok := m.sessions[sessionID]
	if ok {
		s.cancel()
		if s.pty != nil {
			_ = s.pty.Close()
		}
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("SESSION_CLOSED")
	}
	m.setState(sessionID, StateClosed, "")
	return nil
}

func (m *Manager) cleanup(sessionID string) {
	m.mu.Lock()
	if s, ok := m.sessions[sessionID]; ok {
		if s.pty != nil {
			_ = s.pty.Close()
		}
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
}

func (m *Manager) setState(sessionID string, state SessionState, msg string) {
	m.mu.Lock()
	if s, ok := m.sessions[sessionID]; ok {
		s.info.State = string(state)
		s.info.Error = msg
	}
	m.mu.Unlock()
	m.emitState(sessionID, state, msg)
}

func (m *Manager) fail(sessionID string, err error) {
	code, msg := humanError(err)
	m.setState(sessionID, StateFailed, msg)
	m.emit(EventError, ErrorEvent{SessionID: sessionID, Code: code, Message: msg})
}

func (m *Manager) emitState(sessionID string, state SessionState, msg string) {
	m.emit(EventState, StateEvent{SessionID: sessionID, State: string(state), Message: msg})
}

func humanError(err error) (code, msg string) {
	s := err.Error()
	switch {
	case strings.Contains(s, "HOST_NOT_FOUND"):
		return "HOST_NOT_FOUND", "Host not found"
	case strings.Contains(s, "HOST_KEY_UNKNOWN"):
		return "HOST_KEY_UNKNOWN", "Unknown host key"
	case strings.Contains(s, "HOST_KEY_CHANGED"):
		return "HOST_KEY_CHANGED", "Server host key changed"
	case strings.Contains(s, "CREDENTIAL_UNAVAILABLE"):
		return "CREDENTIAL_UNAVAILABLE", "Credential required"
	case strings.Contains(s, "AUTH_FAILED"):
		return "AUTH_FAILED", "Authentication failed"
	case strings.Contains(s, "DIAL_TIMEOUT"):
		return "DIAL_TIMEOUT", "Connection timed out"
	case strings.Contains(s, "DNS_FAILED"):
		return "DNS_FAILED", "Could not resolve host"
	default:
		return "SSH_HANDSHAKE_FAILED", s
	}
}