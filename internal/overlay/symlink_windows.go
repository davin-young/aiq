//go:build windows

package overlay

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// checkSymlinks makes sure links can be created in dir. An overlay home is made of
// symbolic links, and Windows lets an ordinary user create them only with Developer Mode
// on; without it every link would fail one by one and leave a home that has no settings,
// history or projects.
func checkSymlinks(dir string) error {
	probe := filepath.Join(dir, ".aiq-symlink-probe")
	os.Remove(probe)
	err := os.Symlink(dir, probe)
	if err == nil {
		os.Remove(probe)
		return nil
	}
	if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) {
		return fmt.Errorf("Windows will not let this user create symbolic links, which aiq's per-account homes are made of. " +
			"Turn on Developer Mode (Settings > System > For developers), then run the command again")
	}
	return fmt.Errorf("cannot create a symbolic link in %s: %w", dir, err)
}
