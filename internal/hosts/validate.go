package hosts

import (
	"fmt"
	"net"
	"strings"
	"unicode/utf8"
)

func ValidateInput(in HostInput) error {
	NormalizeInput(&in)
	name := in.Name
	if name == "" {
		return fmt.Errorf("HOST_INVALID: address is required")
	}
	if utf8.RuneCountInString(name) > 120 {
		return fmt.Errorf("HOST_INVALID: name too long")
	}
	addr := in.Address
	if addr == "" {
		return fmt.Errorf("HOST_INVALID: address is required")
	}
	if strings.Contains(addr, "://") || strings.Contains(addr, "@") {
		return fmt.Errorf("HOST_INVALID: address must not include scheme or user")
	}
	if _, _, err := net.SplitHostPort(addr); err == nil {
		return fmt.Errorf("HOST_INVALID: use separate port field, not host:port in address")
	}
	if net.ParseIP(addr) == nil {
		if len(addr) > 253 {
			return fmt.Errorf("HOST_INVALID: address too long")
		}
	}
	user := in.Username
	for _, r := range user {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("HOST_INVALID: username contains control characters")
		}
	}
	if in.Port == 0 {
		in.Port = 22
	}
	if in.Port < 1 || in.Port > 65535 {
		return fmt.Errorf("HOST_INVALID: port out of range")
	}
	switch in.AuthMethod {
	case AuthPassword, AuthPrivateKey, AuthAgent:
	default:
		return fmt.Errorf("HOST_INVALID: unknown auth method")
	}
	return nil
}