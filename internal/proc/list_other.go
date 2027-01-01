//go:build !windows

package proc

import "errors"

// List serves Windows, where there is no ps to ask.
func List() (map[int]Info, error) { return nil, errors.ErrUnsupported }
