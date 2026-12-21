package hosts

import (
	"os"
	"os/user"
	"strings"
)

func NormalizeInput(in *HostInput) {
	in.Address = strings.TrimSpace(in.Address)
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		in.Name = in.Address
	}
	in.Username = strings.TrimSpace(in.Username)
}

// EffectiveUsername returns the SSH login name (OpenSSH default: current OS user).
func EffectiveUsername(h Host) string {
	if u := strings.TrimSpace(h.Username); u != "" {
		return u
	}
	if cu, err := user.Current(); err == nil && cu.Username != "" {
		return cu.Username
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return ""
}