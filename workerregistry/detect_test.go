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

// TestResolveHostnameFromRejectsContainerIDs pins the phantom-rack guard
// (card-1b1e93ab): a bare 12-hex Docker container id from os.Hostname()
// must never become a node identity when WORKER_HOSTNAME is unset — it
// normalizes to "unknown". An explicit WORKER_HOSTNAME is honoured
// verbatim even when it happens to be 12 hex chars.
func TestResolveHostnameFromRejectsContainerIDs(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		sysHost string
		want    string
	}{
		{name: "container id normalized", env: "", sysHost: "d7dcc2c2b164", want: "unknown"},
		{name: "all-digit container id normalized", env: "", sysHost: "123456789012", want: "unknown"},
		{name: "explicit env wins even if hex", env: "d7dcc2c2b164", sysHost: "whatever", want: "d7dcc2c2b164"},
		{name: "env beats container-id hostname", env: "pi5", sysHost: "d7dcc2c2b164", want: "pi5"},
		{name: "normal hostname passes", env: "", sysHost: "blackwell", want: "blackwell"},
		{name: "12-char non-hex passes", env: "", sysHost: "workstation1", want: "workstation1"},
		{name: "uppercase hex passes (not docker-shaped)", env: "", sysHost: "D7DCC2C2B164", want: "D7DCC2C2B164"},
		{name: "11 hex chars passes", env: "", sysHost: "d7dcc2c2b16", want: "d7dcc2c2b16"},
		{name: "empty sysHost falls back to unknown", env: "", sysHost: "", want: "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveHostnameFrom(tc.env, tc.sysHost, nil); got != tc.want {
				t.Fatalf("resolveHostnameFrom(%q, %q) = %q, want %q", tc.env, tc.sysHost, got, tc.want)
			}
		})
	}
}

func TestLooksLikeContainerID(t *testing.T) {
	yes := []string{"d7dcc2c2b164", "000000000000", "abcdef012345"}
	no := []string{"", "pi5", "d7dcc2c2b16", "d7dcc2c2b1644", "D7DCC2C2B164", "g7dcc2c2b164", "workstation1"}
	for _, h := range yes {
		if !looksLikeContainerID(h) {
			t.Errorf("looksLikeContainerID(%q) = false, want true", h)
		}
	}
	for _, h := range no {
		if looksLikeContainerID(h) {
			t.Errorf("looksLikeContainerID(%q) = true, want false", h)
		}
	}
}
