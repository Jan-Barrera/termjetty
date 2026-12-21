package hosts

import "testing"

func TestEffectiveUsernameDefaultsToEnv(t *testing.T) {
	t.Setenv("USER", "localuser")
	h := Host{Username: ""}
	if got := EffectiveUsername(h); got == "" {
		t.Fatal("expected default username")
	}
}

func TestValidateAllowsEmptyUsername(t *testing.T) {
	err := ValidateInput(HostInput{
		Name: "alfred", Address: "alfred-int.cdces.dev", Port: 22,
		AuthMethod: AuthAgent,
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}