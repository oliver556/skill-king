//go:build !unix

package mcp

import "os/exec"

func configureProbeProcess(_ *exec.Cmd) {}

func terminateProbeProcessGroup(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
