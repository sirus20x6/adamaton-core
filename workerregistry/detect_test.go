package workerregistry

import (
	"os"
	"testing"
)

// TestResolveHostname pins the node-identity precedence: WORKER_HOSTNAME
// wins (trimmed) when set, and we fall back to os.Hostname() when it is
// empty. This is the guarantee that keeps two compose stacks on one
// physical box from registering under different @suffixes (one box = one
// rack); a regression here re-opens the "machine shows up as two racks" bug.
func TestResolveHostname(t *testing.T) {
	osHost, err := os.Hostname()
	if err != nil || osHost == "" {
		osHost = "unknown"
	}

	cases := []struct {
		name string
		env  string
		set  bool
		want string
	}{
		{name: "env wins", env: "workstation", set: true, want: "workstation"},
		{name: "env trimmed", env: "  workstation  ", set: true, want: "workstation"},
		{name: "blank env falls back to os.Hostname", env: "   ", set: true, want: osHost},
		{name: "unset falls back to os.Hostname", set: false, want: osHost},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.set {
				t.Setenv(nodeNameEnv, tc.env)
			} else {
				// t.Setenv with "" still sets the var (present-but-empty); to
				// exercise the truly-unset path, clear it explicitly.
				os.Unsetenv(nodeNameEnv)
			}
			// nil logger: the fallback path must not panic without a logger.
			if got := resolveHostname(nil); got != tc.want {
				t.Fatalf("resolveHostname() = %q, want %q", got, tc.want)
			}
		})
	}
}
