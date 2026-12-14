package agent

import (
	"os"
	"strings"
	"testing"
)

func TestUntrustedBoundaryEnabled(t *testing.T) {
	for _, tc := range []struct {
		env  string
		want bool
	}{
		{"", true},
		{"0", false},
		{"false", false},
		{"off", false},
		{"no", false},
		{" FALSE ", false},
		{"Off", false},
		{"NO", false},
		{"1", true},
		{"true", true},
		{"on", true},
		{"yes", true},
		{" TRUE ", true},
		{"anything", true},
	} {
		t.Setenv("ARTEX_UNTRUSTED_BOUNDARY", tc.env)
		if got := untrustedBoundaryEnabled(); got != tc.want {
			t.Errorf("ARTEX_UNTRUSTED_BOUNDARY=%q: got %v, want %v", tc.env, got, tc.want)
		}
	}
}

func TestUntrustedBoundaryEnabledWhenUnset(t *testing.T) {
	t.Setenv("ARTEX_UNTRUSTED_BOUNDARY", "0") // registers restoration of the original value
	os.Unsetenv("ARTEX_UNTRUSTED_BOUNDARY")
	if !untrustedBoundaryEnabled() {
		t.Fatal("ARTEX_UNTRUSTED_BOUNDARY unset: got false, want true")
	}
}

// Structural, not behavioural: the fence now wraps the provider at the single
// dispatch point in NewProvider (both the affinity and plain branches), so both
// wire formats get it. A second wrapper per provider would double every frame.
func TestUntrustedBoundaryWiredAtDispatch(t *testing.T) {
	src, err := os.ReadFile("provider.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(src), "&untrustedFenceProvider{"); n != 2 {
		t.Errorf("provider.go wraps the fence %d times, want 2 (affinity + plain branch)", n)
	}
	fence, err := os.ReadFile("untrusted_fence.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(fence), "fenceCompletion(req)"); n != 2 {
		t.Errorf("fenceCompletion called %d times in the provider, want 2 (Complete + Stream)", n)
	}
}
