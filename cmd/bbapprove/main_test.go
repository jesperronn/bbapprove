package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWantsTUI(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"-i"}, true},
		{[]string{"--interactive", "--apply"}, true},
		{[]string{"--apply"}, false},
		{[]string{"-i", "--init"}, false},
		{[]string{"-i", "--outdated"}, false},
		{[]string{"--update", "-i"}, false},
		{[]string{"--init", "--force", "--interactive"}, false},
		{[]string{"-i", "--print-config"}, false},
		{[]string{"doctor", "-i"}, false},
		{[]string{"-i", "doctor", "--offline"}, false},
	} {
		if got := wantsTUI(tc.args); got != tc.want {
			t.Errorf("wantsTUI(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestWantsVersion(t *testing.T) {
	for args, want := range map[string]bool{"--version": true, "version": true, "--apply --version": true, "-V": false, "--apply": false, "": false} {
		if got := wantsVersion(strings.Fields(args)); got != want {
			t.Errorf("wantsVersion(%q) = %v, want %v", args, got, want)
		}
	}
}

// bin/build embeds the version with -ldflags; --version and version work without a config or credentials.
func TestExecutableReportsTheEmbeddedVersion(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "bbapprove")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	flag := "-X bbapprove/internal/version.Version=v7.6.5-test"
	if output, err := exec.Command("go", "build", "-ldflags", flag, "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	for _, args := range [][]string{{"--version"}, {"version"}} {
		command := exec.Command(binary, args...)
		command.Env = []string{}
		out, err := command.Output()
		if err != nil || !strings.HasPrefix(string(out), "bbapprove v7.6.5-test (") {
			t.Errorf("%v: %q %v", args, out, err)
		}
	}
}
