//go:build unix

package proc

import "syscall"

// Terminate ends the process pid at once. The caller has checked that pid is the
// process it means.
func Terminate(pid int) error { return syscall.Kill(pid, syscall.SIGKILL) }
