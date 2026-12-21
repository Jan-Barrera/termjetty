package localshell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

type Session struct {
	cmd    *exec.Cmd
	pty    *os.File
	stderr io.Reader
	mu     sync.Mutex
	closed bool
}

func Open(cols, rows int) (*Session, error) {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	cmd := exec.Command(shell)
	cmd.Env = os.Environ()
	cmd.Dir, _ = os.UserHomeDir()

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("PTY_FAILED: %w", err)
	}
	if err := pty.Setsize(ptmx, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}); err != nil {
		_ = ptmx.Close()
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("PTY_FAILED: %w", err)
	}
	return &Session{cmd: cmd, pty: ptmx}, nil
}

func (s *Session) Write(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("SESSION_CLOSED")
	}
	_, err := s.pty.Write(data)
	return err
}

func (s *Session) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("SESSION_CLOSED")
	}
	return pty.Setsize(s.pty, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
}

func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	err := s.pty.Close()
	if s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
	}
	return err
}

func (s *Session) OutputReader() io.Reader { return s.pty }
func (s *Session) ErrReader() io.Reader    { return s.stderr }
func (s *Session) Wait() error             { return s.cmd.Wait() }