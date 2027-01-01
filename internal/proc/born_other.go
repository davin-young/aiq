//go:build !windows

package proc

import (
	"errors"
	"time"
)

// Born and TerminateBorn serve the Windows service (internal/daemon/service_task.go),
// which no other system runs.

// Info is one process in a listing: its parent's pid and when it was created.
type Info struct {
	Parent int
	Born   time.Time
}

func Born(pid int) (time.Time, error) {
	return time.Time{}, errors.ErrUnsupported
}

func TerminateBorn(pid int, same func(born time.Time) bool, wait time.Duration) (bool, error) {
	return false, errors.ErrUnsupported
}
