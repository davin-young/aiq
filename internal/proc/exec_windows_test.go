package proc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestExecHelper runs Exec in a copy of the test binary, as aiq would run a CLI: its exit
// code is the helper's exit code. It is a no-op outside that copy.
func TestExecHelper(t *testing.T) {
	cmdline := os.Getenv("AIQ_TEST_EXEC")
	if cmdline == "" {
		t.Skip("helper for the Exec tests")
	}
	comspec := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	err := Exec(comspec, []string{comspec, "/d", "/c", cmdline}, os.Environ())
	fmt.Fprintln(os.Stderr, "Exec returned:", err)
	os.Exit(99)
}

func runExecHelper(t *testing.T, cmdline string) int {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestExecHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "AIQ_TEST_EXEC="+cmdline)
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exitErr):
		if exitErr.ExitCode() == 99 {
			t.Fatalf("Exec returned instead of exiting: %s", out)
		}
		return exitErr.ExitCode()
	}
	t.Fatalf("helper: %v: %s", err, out)
	return -1
}

// aiq exits with the CLI's exit code, as one process would under exec(2).
func TestExecExitsWithTheChildsCode(t *testing.T) {
	for _, code := range []int{0, 1, 7, 255} {
		if got := runExecHelper(t, fmt.Sprintf("exit %d", code)); got != code {
			t.Errorf("child exited %d, aiq exited %d", code, got)
		}
	}
}

// A process the CLI leaves running ends when aiq exits: it is in aiq's job.
func TestExecEndsWhatTheChildLeftBehind(t *testing.T) {
	// A copy of ping under a name of its own, so the test can find exactly its process.
	name := fmt.Sprintf("aiq-test-left-%d.exe", time.Now().UnixNano())
	sleeper := filepath.Join(t.TempDir(), name)
	copyFile(t, filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE"), sleeper)
	t.Cleanup(func() { killByName(name) })

	if strings.ContainsAny(sleeper, " \"") {
		t.Skipf("temporary path %q needs quoting, which cmd /c reads differently from Go", sleeper)
	}
	// The CLI starts the sleeper, waits two seconds and exits 3; the test sees the
	// sleeper run before aiq exits, so its absence afterwards is the job's doing.
	cmd := exec.Command(os.Args[0], "-test.run=^TestExecHelper$", "-test.count=1")
	cmd.Env = append(os.Environ(), "AIQ_TEST_EXEC="+fmt.Sprintf(`start /b %s -n 60 127.0.0.1 >NUL & ping -n 3 127.0.0.1 >NUL & exit 3`, sleeper))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	seen := false
	for i := 0; i < 40 && !seen; i++ {
		seen = len(pidsByName(name)) > 0
		time.Sleep(50 * time.Millisecond)
	}
	err := cmd.Wait()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Fatalf("aiq ended with %v, want exit 3", err)
	}
	if !seen {
		t.Fatal("the sleeper never ran, so this test shows nothing")
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(pidsByName(name)) > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%s still runs after aiq exited", name)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// Parent names this process's parent: the go test runner when run by go test.
func TestParentNamesTheParent(t *testing.T) {
	ppid, exe, err := Parent(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if ppid != os.Getppid() {
		t.Errorf("parent %d, want %d", ppid, os.Getppid())
	}
	if _, me, err := Parent(os.Getpid()); err != nil || !strings.EqualFold(me, filepath.Base(os.Args[0])) {
		t.Errorf("own name %q (%v), want %q", me, err, filepath.Base(os.Args[0]))
	}
	_ = exe
	if _, _, err := Parent(1 << 30); err == nil {
		t.Error("a pid that does not exist has a parent")
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

func pidsByName(name string) []uint32 {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var pids []uint32
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), name) {
			pids = append(pids, e.ProcessID)
		}
	}
	return pids
}

func killByName(name string) {
	for _, pid := range pidsByName(name) {
		Terminate(int(pid))
	}
}
