// Package version reports the build version of a command. This file is identical in every Go tool of the
// family (kept in sync with filemirror-fmr), so keep it free of project-specific names.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

// Version is set at build time: -ldflags "-X <module>/internal/version.Version=$(git describe --tags --always --dirty)".
// Left empty (go build or go install without bin/build), String falls back to the version Go recorded in the binary.
var Version = ""

// String returns the build version: the ldflags value, else the module version from the build info, else "dev".
func String() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// Commit returns the short VCS revision recorded by the Go toolchain, or "" when there is none.
func Commit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && len(s.Value) >= 7 {
			return s.Value[:7]
		}
	}
	return ""
}

// Line is the one-line text printed by --version and the version command.
func Line(tool string) string {
	details := []string{runtime.Version()}
	if c := Commit(); c != "" && !strings.Contains(String(), c) {
		details = append([]string{"commit " + c}, details...)
	}
	return fmt.Sprintf("%s %s (%s)", tool, String(), strings.Join(details, ", "))
}
