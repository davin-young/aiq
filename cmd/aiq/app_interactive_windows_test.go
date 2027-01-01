package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// On Windows the bridge reads the system's process table where it asks ps elsewhere. It
// must answer what linking an interactive session asks of it: that a lease's process is
// the one that took the lease, and which processes descend from it.
func TestAppProcsOnWindows(t *testing.T) {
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

	procs, err := appProductionProcs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	self, child, now := os.Getpid(), cmd.Process.Pid, time.Now().Unix()
	if !procs.sameLeaseProcess(self, now) {
		t.Error("this process does not read as one that started before now")
	}
	if procs.sameLeaseProcess(self, procs[self].start.Unix()-60) {
		t.Error("this process reads as the holder of a lease taken a minute before it started")
	}
	if !procs.ancestor(self, child) || procs.ancestor(child, self) {
		t.Error("the child's ancestry is wrong")
	}
	found := false
	for _, pid := range procs.selfAndDescendants(self) {
		found = found || pid == child
	}
	if !found {
		t.Error("the child is not among this process's descendants")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := appProductionProcs(ctx); err == nil {
		t.Error("a cancelled listing answered")
	}
}
