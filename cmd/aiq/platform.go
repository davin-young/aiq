package main

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
)

// goos is the system aiq runs on. Tests set it to check the Windows gate from any system.
var goos = runtime.GOOS

// windowsRefused is what aiq does not offer on Windows yet. Everything else runs there:
// the account commands, routed launches through the shims and `aiq run`, polls, status,
// the daemon (as a scheduled task), doctor, the start menu, the resume browser and long
// sessions in a Herdr terminal. Each entry is a command and, where only some of its forms
// are refused, those subcommands; nil refuses every form.
//
//   - asks: the asks screen, its watcher and its service; asks list only reads.
//   - statusline install: the status line it installs runs aiq's status-line command,
//     which does nothing on Windows yet (see windowsQuiet), so it would blank the
//     user's status line.
//   - ui: the browser navigator's unlock is refused by its own check (errUIPlatform).
//     `aiq ui --herdr`, the Herdr app's tab, needs no browser and no login, and runs.
var windowsRefused = map[string][]string{
	"statusline": {"install"},
}

// windowsQuiet are the status lines, which a provider calls on its own. aiq installs none
// on Windows yet, and they promise to exit 0, so there they do nothing and exit 0. The
// hooks of a long session run on Windows as they do elsewhere.
var windowsQuiet = []string{"claude-statusline", "agy-statusline"}

// windowsGate decides, before anything else runs, whether args may run on this system. On
// Windows, a status line is quiet (it does nothing and exits 0), a command in
// windowsRefused and the asks screens are refused, and the rest runs. Elsewhere everything
// runs.
func windowsGate(args []string) (quiet bool, err error) {
	if goos != "windows" {
		return false, nil
	}
	if len(args) == 0 {
		return false, nil // bare aiq opens the start menu; see main
	}
	cmd, rest := args[0], args[1:]
	switch {
	case cmd == "ui" && len(rest) == 1 && rest[0] == "--herdr":
		return false, nil // the Herdr app's tab: no browser, no login
	case cmd == "ui":
		o, err := parseUIArgs(rest)
		if err != nil {
			return false, err
		}
		if o.mode == uiHelp {
			return false, nil
		}
		return false, errUIPlatform
	case slices.Contains(windowsQuiet, cmd):
		return true, nil
	case cmd == "asks" && (len(rest) == 0 || rest[0] != "list"):
		return false, errWindowsCommand(args)
	}
	subs, refused := windowsRefused[cmd]
	if refused && (subs == nil || len(rest) > 0 && slices.Contains(subs, rest[0])) {
		return false, errWindowsCommand(args)
	}
	return false, nil
}

func errWindowsCommand(args []string) error {
	what := args[0]
	if len(args) > 1 {
		what += " " + args[1]
	}
	return fmt.Errorf("aiq %s is not supported on Windows yet. Not on Windows yet: the asks screens (asks list works), statusline install and the browser form of ui (ui --herdr works)", what)
}

// errWindowsScreen is the backstop for the asks screens, which the gate refuses on Windows.
var errWindowsScreen = errors.New("this full-screen view is not supported on Windows yet")

// hookProgram is aiq's own path as a provider's hook command names it. A provider hands
// the command to a shell, and on Windows that may be Git Bash, which reads a backslash as
// an escape, so there the path goes with forward slashes, which cmd, PowerShell and Bash
// all take, and in quotes when it has a space.
func hookProgram(self string) string {
	if goos != "windows" {
		return self
	}
	self = strings.ReplaceAll(self, `\`, "/")
	if strings.ContainsAny(self, " \t") {
		return `"` + self + `"`
	}
	return self
}
