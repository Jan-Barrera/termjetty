package sshclient

import (
	"fmt"
	"io"
	"sync"

	gossh "golang.org/x/crypto/ssh"
)

type PtySession struct {
	client  *gossh.Client
	session *gossh.Session
	stdin   io.WriteCloser
	stdout  io.Reader
	stderr  io.Reader
	mu      sync.Mutex
	closed  bool
}

func OpenShell(client *gossh.Client, cols, rows int) (*PtySession, error) {
	sess, err := client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("PTY_FAILED: %w", err)
	}
	modes := gossh.TerminalModes{
		gossh.ECHO:          1,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}
	if err := sess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = sess.Close()
		return nil, fmt.Errorf("PTY_FAILED: %w", err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		_ = sess.Close()
		return nil, err
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		_ = sess.Close()
		return nil, err
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		_ = sess.Close()
		return nil, err
	}
	if err := sess.Shell(); err != nil {
		_ = sess.Close()
		return nil, fmt.Errorf("PTY_FAILED: %w", err)
	}
	return &PtySession{
		client:  client,
		session: sess,
		stdin:   stdin,
		stdout:  stdout,
		stderr:  stderr,
	}, nil
}

func (p *PtySession) Write(data []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return fmt.Errorf("SESSION_CLOSED")
	}
	_, err := p.stdin.Write(data)
	return err
}

func (p *PtySession) Resize(cols, rows int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return fmt.Errorf("SESSION_CLOSED")
	}
	return p.session.WindowChange(rows, cols)
}

func (p *PtySession) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true
	err := p.session.Close()
	_ = p.client.Close()
	return err
}

func (p *PtySession) OutputReader() io.Reader { return p.stdout }
func (p *PtySession) ErrReader() io.Reader    { return p.stderr }
func (p *PtySession) Wait() error             { return p.session.Wait() }