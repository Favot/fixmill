package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewRootCmd_HelpMentionsProgramName(t *testing.T) {
	cmd := NewRootCmd()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(--help): %v", err)
	}

	if !strings.Contains(buf.String(), "fixmill") {
		t.Errorf("expected help text to mention 'fixmill', got:\n%s", buf.String())
	}
}