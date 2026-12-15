package version

import (
	"strings"
	"testing"
)

func TestStringPrefersTheBuildValue(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "v9.8.7-3-gabcdef0"
	if got := String(); got != "v9.8.7-3-gabcdef0" {
		t.Fatalf("String() = %q", got)
	}
	if line := Line("tool"); !strings.HasPrefix(line, "tool v9.8.7-3-gabcdef0 (") || !strings.Contains(line, "go1") {
		t.Fatalf("Line() = %q", line)
	}
}

func TestStringFallsBackWithoutLdflags(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = ""
	if String() == "" {
		t.Fatal("String() must never be empty")
	}
}
