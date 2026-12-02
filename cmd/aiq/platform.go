package main

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
)

// goos is the system aiq runs on. Tests set it to check the Windows gate from any system.
var goos = runtime.GOOS

// windowsRefused is what aiq does not offer on Windows yet. Everything else runs there:
// the account commands, routed launches through the shims and `aiq run`, polls, status,
// the daemon (as a scheduled task), doctor and the read-only views. Each entry is a
// command and, where only some of its forms are refused, those subcommands; nil refuses
// every form.
//
//   - long, __app: long sessions and the navigator's app bridge drive tmux or Herdr
//     panes, which have no Windows counterpart in aiq yet.
//   - resume: the session browser takes a raw screen; resume --print only prints.
//   - asks: the asks screen, its watcher and its service; asks list only reads.
//   - statusline install: the status line it installs runs aiq's status-line command,
//     which does nothing on Windows yet (see windowsQuiet), so it would blank the
//     user's status line.
//   - ui: the navigator unlock is refused by its own check (errUIPlatform).
var windowsRefused = map[string][]string{
	"long":       nil,
	"__app":      nil,
	"statusline": {"install"},
}

// windowsQuiet are entry points a provider calls on its own: hooks and status lines. Only
// long sessions and the status-line install use them, and neither runs on Windows yet, so
// there they do nothing and exit 0, as they promise to.
var windowsQuiet = []string{"claude-hook", "codex-hook", "agy-hook", "claude-statusline", "agy-statusline"}

// windowsGate decides, before anything else runs, whether args may run on this system. On
// Windows, a provider entry point is quiet (it does nothing and exits 0), a command in
// windowsRefused, the resume browser and the asks screens are refused, and the rest runs.
// Elsewhere everything runs.
func windowsGate(args []string) (quiet bool, err error) {
	if goos != "windows" {
		return false, nil
	}
	if len(args) == 0 {
		return false, nil // bare aiq prints the command list on Windows; see main
	}
	cmd, rest := args[0], args[1:]
	switch {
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
	case cmd == "resume" && !resumePrintsOnly(rest):
		return false, errWindowsCommand(args)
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
	return fmt.Errorf("aiq %s is not supported on Windows yet. Not on Windows yet: long sessions, the start menu, the resume browser (resume --print works), the asks screens (asks list works), statusline install and ui", what)
}

// resumePrintsOnly says resume's own parsing reads args as --print: a -p after --, or as a
// launcher's name, is not one.
func resumePrintsOnly(args []string) bool {
	o, err := parseResumeArgs(args)
	return err == nil && o.print
}

// errWindowsScreen is the backstop for the full screens, which the gate refuses on Windows.
var errWindowsScreen = errors.New("full-screen views are not supported on Windows yet")
