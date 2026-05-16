//go:build unix

package subprocess

import (
	"os/exec"
	"syscall"
)

// configureProcessGroup makes the child the leader of its own process group
// so we can signal the entire descendant tree on cancel/timeout. Mirrors the
// pattern in cmd/workflow-ui-demo/proc_unix.go.
func configureProcessGroup(c *exec.Cmd) {
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.Setpgid = true
}

// signalProcessGroup sends sig to the negative pid (which is the process
// group ID when the child was spawned with Setpgid=true), reaching the
// child and any of its descendants in one shot.
func signalProcessGroup(pid int, sig syscall.Signal) error {
	return syscall.Kill(-pid, sig)
}
