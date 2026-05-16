//go:build !unix

package subprocess

import (
	"os"
	"os/exec"
	"syscall"
)

// configureProcessGroup is a no-op on non-Unix platforms. Process-group
// based subprocess kill is Linux/Darwin specific.
func configureProcessGroup(_ *exec.Cmd) {}

// signalProcessGroup falls back to direct process signaling on platforms
// that don't support process-group kill.
func signalProcessGroup(pid int, sig syscall.Signal) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Signal(sig)
}
