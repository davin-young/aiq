//go:build windows

package proc

import "golang.org/x/sys/windows"

// Terminate ends the process pid at once. The caller has checked that pid is the
// process it means: Windows reuses numbers.
func Terminate(pid int) error {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.TerminateProcess(h, 1)
}
