package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestNewRootCmd_HelpMentionsProgramName is the first test of the binary.
// It runs the root command with --help and asserts the program name shows
// up in the rendered help text. That's the smallest end-to-end check that
// cobra is wired correctly: command construction + flag parsing + template
// rendering all work.
func TestNewRootCmd_HelpMentionsProgramName(t *testing.T) {
	cmd := NewRootCmd()

	// cobra writes to os.Stdout/Stderr by default. For tests we redirect to
	// a buffer so we can assert on the rendered text without polluting
	// the test runner's output.
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(--help) returned error: %v", err)
	}

	if !strings.Contains(buf.String(), "fixmill") {
		t.Errorf("expected help text to mention program name %q, got:\n%s",
			"fixmill", buf.String())
	}
}