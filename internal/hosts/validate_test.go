package hosts

import "testing"

func TestValidateInputRejectsEmbeddedPort(t *testing.T) {
	err := ValidateInput(HostInput{
		Name: "x", Address: "example.com:22", Port: 22, Username: "u", AuthMethod: AuthPassword,
	})
	if err == nil {
		t.Fatal("expected error for address with port")
	}
}

func TestValidateInputAcceptsIPv4(t *testing.T) {
	err := ValidateInput(HostInput{
		Name: "x", Address: "203.0.113.10", Port: 22, Username: "u", AuthMethod: AuthAgent,
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}