//go:build !windows

package tunnel

import "os/exec"

func configureChild(cmd *exec.Cmd) {}
