// Command bbapprove-go: Go port of the non-interactive bbapprove core.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/term"

	"bbapprove/internal/app"
	"bbapprove/internal/config"
	"bbapprove/internal/tui"
	"bbapprove/internal/version"
)

func main() {
	// The version is embedded by bin/build (-X bbapprove/internal/version.Version=...); it needs no config, credentials or network.
	if wantsVersion(os.Args[1:]) {
		fmt.Println(version.Line("bbapprove"))
		return
	}
	fd := int(os.Stdout.Fd())
	tty := term.IsTerminal(fd)
	width := 0
	if tty {
		if w, _, err := term.GetSize(fd); err == nil {
			width = w
		}
	}
	// Setup prompts need a human on both ends: answers come from stdin, prompts go to stderr.
	setupTTY := func() bool { return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) }
	if wantsTUI(os.Args[1:]) {
		os.Exit(tui.Run(context.Background(), tui.RunOptions{
			Args: os.Args[1:], Environ: os.Environ(), RepoDir: repoDir(),
			Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Version: version.String(),
			Interactive: setupTTY,
		}))
	}
	os.Exit(app.Run(context.Background(), app.Options{
		Args: os.Args[1:], Environ: os.Environ(), RepoDir: repoDir(),
		Stdout: os.Stdout, Stderr: os.Stderr, IsTTY: tty, StderrTTY: term.IsTerminal(int(os.Stderr.Fd())), Width: width, Version: version.String(),
		Interactive: setupTTY, Stdin: os.Stdin,
	}))
}

// repoDir is the install root of the running binary (see config.RootOfExecutable).
func repoDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	return config.RootOfExecutable(exe)
}

// wantsTUI reports whether -i selects the interactive TUI. --print-config and --init are handled by
// the plain CLI, even with -i; so are doctor, --outdated and --update.
func wantsTUI(args []string) bool {
	interactive, plain := false, false
	for _, a := range args {
		interactive = interactive || a == "-i" || a == "--interactive"
		plain = plain || a == "doctor" || a == "--print-config" || a == "--init" || a == "--outdated" || a == "--update"
	}
	return interactive && !plain
}

// wantsVersion reports whether the arguments ask for the version: the version command, or --version anywhere.
func wantsVersion(args []string) bool {
	if len(args) > 0 && args[0] == "version" {
		return true
	}
	for _, a := range args {
		if a == "--version" {
			return true
		}
	}
	return false
}
