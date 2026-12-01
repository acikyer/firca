//go:build !windows

package herdr

import "os/exec"

func hideWindow(*exec.Cmd) {}
