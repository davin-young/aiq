//go:build windows

package proc

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// List is one listing of this machine's processes, as `ps -A -o pid,ppid,lstart` gives
// elsewhere. Windows keeps a parent's pid after the parent has gone and may give the
// number to a later process, so a parent that is younger than its child is not its
// parent and reads as 0. A process this user may not open has no creation time.
func List() (map[int]Info, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("process snapshot: %w", err)
	}
	defer windows.CloseHandle(snap)
	out := map[int]Info{}
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		info := Info{Parent: int(e.ParentProcessID)}
		if at, err := Born(int(e.ProcessID)); err == nil {
			info.Born = at
		}
		out[int(e.ProcessID)] = info
	}
	for pid, info := range out {
		parent, ok := out[info.Parent]
		if !ok || info.Born.IsZero() || parent.Born.IsZero() || parent.Born.After(info.Born) {
			info.Parent = 0
			out[pid] = info
		}
	}
	return out, nil
}
