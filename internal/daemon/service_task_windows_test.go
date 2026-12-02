package daemon

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// winQuote's output reads back, through Windows' own parser, as the arguments it quoted.
func TestWinQuoteRoundTrips(t *testing.T) {
	args := []string{`C:\Program Files\aiq\aiq.exe`, `plain`, ``, `a "quoted" word`, `trailing\`, `C:\dir with space\`,
		`back\\"slash`, "tab\there", `\\server\share`}
	var line []string
	for _, a := range args {
		line = append(line, winQuote(a))
	}
	got, err := windows.DecomposeCommandLine("prog " + strings.Join(line, " "))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(args)+1 {
		t.Fatalf("got %d arguments %q, want %d", len(got), got, len(args)+1)
	}
	for i, a := range args {
		if got[i+1] != a {
			t.Errorf("argument %d: got %q, want %q", i, got[i+1], a)
		}
	}
}

// The task starts aiq __service hidden, with the service's files and arguments, for the
// installing user; Runs recognises its own binary and only that.
func TestTaskDefinition(t *testing.T) {
	t.Setenv("AIQ_DATA_DIR", t.TempDir())
	s := Service{Label: "dev.aiq.test", Description: "test & co", Args: []string{"daemon", "run"}, LogName: "test.log"}
	def, err := s.taskXML(`C:\Program Files\aiq\aiq.exe`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<Command>conhost.exe</Command>",
		`--headless &quot;C:\Program Files\aiq\aiq.exe&quot; __service dev.aiq.test`,
		" -- daemon run</Arguments>",
		"<Description>test &amp; co</Description>",
		"<LogonType>InteractiveToken</LogonType>",
		"<RunLevel>LeastPrivilege</RunLevel>",
		"<MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>",
		"<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>",
	} {
		if !strings.Contains(def, want) {
			t.Errorf("definition lacks %q:\n%s", want, def)
		}
	}
	if runs, err := s.Runs(`C:\x\aiq.exe`); runs || err != nil {
		t.Fatalf("with nothing installed: %v, %v", runs, err)
	}
	if err := os.MkdirAll(servicesDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	mine, _ := s.taskXML(`C:\x a\aiq.exe`)
	if err := os.WriteFile(s.taskXMLPath(), utf16File(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	if runs, err := s.Runs(`C:\x a\aiq.exe`); !runs || err != nil {
		t.Errorf("own binary: %v, %v", runs, err)
	}
	for _, other := range []string{`C:\x a\ai.exe`, `C:\y\aiq.exe`} {
		if runs, _ := s.Runs(other); runs {
			t.Errorf("sees %s", other)
		}
	}
}

// A pid file names the service only while its process is an aiq: a stale file, a dead
// pid or a reused number running something else reads as not running.
func TestTaskPIDNeedsALiveAiq(t *testing.T) {
	t.Setenv("AIQ_DATA_DIR", t.TempDir())
	s := Service{Label: "dev.aiq.test"}
	if err := os.MkdirAll(servicesDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if s.taskPID() != 0 {
		t.Fatal("no pid file read as running")
	}
	// This test binary is alive but is not aiq.exe.
	os.WriteFile(s.PIDPath(), []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)
	if s.taskPID() != 0 {
		t.Error("a pid whose process is not aiq read as the service")
	}
	os.WriteFile(s.PIDPath(), []byte("not a pid"), 0o600)
	if s.taskPID() != 0 {
		t.Error("a garbled pid file read as running")
	}
	if active, err := s.Active(); active || err != nil {
		t.Errorf("Active: %v, %v", active, err)
	}
}

// Install refuses a carried variable it cannot save as one line, before registering
// anything.
func TestTaskInstallRefusesAMultiLineValue(t *testing.T) {
	t.Setenv("AIQ_DATA_DIR", t.TempDir())
	t.Setenv("AIQ_TEST_CARRIED", "C:\a\nb")
	var calls []string
	old := manage
	manage = func(name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return nil, nil
	}
	t.Cleanup(func() { manage = old })
	s := Service{Label: "dev.aiq.test", Args: []string{"daemon", "run"}, Env: []string{"AIQ_TEST_CARRIED"}}
	if _, err := s.Install(`C:\x\aiq.exe`); err == nil || !strings.Contains(err.Error(), "line break") {
		t.Fatalf("install: %v", err)
	}
	if len(calls) != 0 {
		t.Errorf("registered despite the refusal: %q", calls)
	}
	if _, err := os.Stat(filepath.Join(servicesDir(), "dev.aiq.test.xml")); err == nil {
		t.Error("wrote the definition despite the refusal")
	}
}
