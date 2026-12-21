package hosts

import "time"

type AuthMethod string

const (
	AuthPassword   AuthMethod = "password"
	AuthPrivateKey AuthMethod = "private_key"
	AuthAgent      AuthMethod = "agent"
)

type Host struct {
	ID             string
	Name           string
	Address        string
	Port           uint16
	Username       string
	AuthMethod     AuthMethod
	PrivateKeyPath *string
	CredentialRef  *string
	Favorite       bool
	Tags           []string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type HostInput struct {
	Name           string     `json:"name"`
	Address        string     `json:"address"`
	Port           uint16     `json:"port"`
	Username       string     `json:"username"`
	AuthMethod     AuthMethod `json:"authMethod"`
	PrivateKeyPath *string    `json:"privateKeyPath,omitempty"`
	Secret         *string    `json:"secret,omitempty"`
	Favorite       bool       `json:"favorite"`
	Tags           []string   `json:"tags"`
}

type HostDTO struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Address        string     `json:"address"`
	Port           uint16     `json:"port"`
	Username       string     `json:"username"`
	AuthMethod     AuthMethod `json:"authMethod"`
	PrivateKeyPath *string    `json:"privateKeyPath,omitempty"`
	HasCredential  bool       `json:"hasCredential"`
	Favorite       bool       `json:"favorite"`
	Tags           []string   `json:"tags"`
}