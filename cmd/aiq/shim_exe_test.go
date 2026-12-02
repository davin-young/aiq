package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orlenko/aiq/internal/config"
	"github.com/orlenko/aiq/internal/paths"
)

// A copy of aiq in the shim directory routes the name it is called by; aiq anywhere
// else, or under its own name, is plain aiq.
func TestShimArgs(t *testing.T) {
	asWindows(t)
	root := t.TempDir()
	t.Setenv("AIQ_DATA_DIR", filepath.Join(root, "data"))
	t.Setenv("AIQ_CONFIG", filepath.Join(root, "config.toml"))
	shims := paths.ShimsDir()
	cfg := &config.Config{Launchers: map[string]config.Launcher{"boxed": {Provider: "claude", Command: `C:\box\run.exe`}}}
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		exe  string
		ok   bool
		want []string
	}{
		{filepath.Join(shims, "claude.exe"), true, []string{"run", "claude", "--", "-p", "hi"}},
		{filepath.Join(strings.ToUpper(shims), "CODEX.EXE"), true, []string{"run", "codex", "--", "-p", "hi"}},
		{filepath.Join(shims, "BOXED.EXE"), true, []string{"run", "claude", "--launcher", "boxed", "--", "-p", "hi"}},
		{filepath.Join(shims, "aiq.exe"), false, nil},
		{filepath.Join(root, "bin", "claude.exe"), false, nil},
		{filepath.Join(root, "bin", "aiq.exe"), false, nil},
	}
	for _, c := range cases {
		got, ok, err := shimArgs(c.exe, []string{"-p", "hi"})
		if err != nil || ok != c.ok || !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, %v, %v; want %q, %v", c.exe, got, ok, err, c.want, c.ok)
		}
	}
	if _, ok, err := shimArgs(filepath.Join(shims, "gone.exe"), nil); !ok || err == nil {
		t.Errorf("a shim for nothing registered: ok %v, err %v; want an error", ok, err)
	}
}

// shim install writes a copy of the running binary per provider, and a second install
// replaces them in place.
func TestInstallExeShims(t *testing.T) {
	asWindows(t)
	root := t.TempDir()
	t.Setenv("AIQ_DATA_DIR", filepath.Join(root, "data"))
	t.Setenv("AIQ_CONFIG", filepath.Join(root, "config.toml"))
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	selfInfo, err := os.Stat(self)
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout, _ = os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	defer func() { os.Stdout.Close(); os.Stdout = stdout }()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	for round := 0; round < 2; round++ {
		if err := installExeShims(cfg); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
	}
	for _, p := range config.Providers {
		info, err := os.Stat(paths.ShimPath(p))
		if !cfg.ShimEnabled(p) {
			if !os.IsNotExist(err) {
				t.Errorf("%s: a shim for a provider whose shim is off (%v)", p, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", p, err)
			continue
		}
		if info.Size() != selfInfo.Size() {
			t.Errorf("%s: %d bytes, want %d", p, info.Size(), selfInfo.Size())
		}
	}
	if left, _ := filepath.Glob(filepath.Join(paths.ShimsDir(), "*.old-*")); len(left) > 0 {
		t.Errorf("replaced shims left behind: %q", left)
	}
}
