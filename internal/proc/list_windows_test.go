package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The listing holds this process and a child it started, each with its creation time,
// and the child names this process as its parent.
func TestListHoldsThisProcessAndItsChild(t *testing.T) {
	comspec := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	cmd := exec.Command(comspec, "/d", "/c", "pause")
	stdin, err := cmd.StdinPipe() // pause waits on it
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	self, ok := list[os.Getpid()]
	if !ok || self.Born.IsZero() || time.Since(self.Born) < 0 || time.Since(self.Born) > time.Hour {
		t.Fatalf("this process: %+v, listed %v", self, ok)
	}
	if at, err := Born(os.Getpid()); err != nil || !at.Equal(self.Born) {
		t.Errorf("Born = %v, %v; the listing says %v", at, err, self.Born)
	}
	child, ok := list[cmd.Process.Pid]
	if !ok || child.Parent != os.Getpid() || child.Born.Before(self.Born) {
		t.Errorf("the child: %+v, listed %v; want parent %d and a later creation time", child, ok, os.Getpid())
	}
	// A parent is never younger than its child: a pid that outlived its process and
	// passed to a newer one is not a parent.
	for pid, info := range list {
		if info.Parent == 0 {
			continue
		}
		if parent := list[info.Parent]; parent.Born.IsZero() || parent.Born.After(info.Born) {
			t.Errorf("pid %d keeps parent %d, which is younger or unknown", pid, info.Parent)
		}
	}
}
