package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

// TestRootCmd_HelpListsServe pins the cobra command tree shape: the root
// must register the serve subcommand so users see it in --help output.
// This is the user-facing contract — if someone removes the AddCommand
// call in NewRootCmd, this test fails immediately.
func TestRootCmd_HelpListsServe(t *testing.T) {
	cmd := NewRootCmd()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(--help): %v", err)
	}

	if !strings.Contains(buf.String(), "serve") {
		t.Errorf("expected --help to list 'serve' subcommand, got:\n%s", buf.String())
	}
}

// TestServe_LogsStartupAndExitsOnCancel exercises the serve command end-to-end
// without actually trapping signals: we pre-cancel the cobra command's
// context so signal.NotifyContext's returned child is already Done, and
// `<-ctx.Done()` in newServeCmd unblocks immediately.
//
// The test also swaps slog.Default() with a text handler writing to a buffer,
// so we can assert that serve actually emitted the expected log lines.
// t.Cleanup restores the previous default so other tests are unaffected.
func TestServe_LogsStartupAndExitsOnCancel(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))
	t.Cleanup(func() { slog.SetDefault(prevLogger) })

	cmd := NewRootCmd()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancel — serve should observe Done on first select
	cmd.SetContext(ctx)
	cmd.SetArgs([]string{"serve"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(serve) with cancelled context: %v", err)
	}

	out := logBuf.String()
	if !strings.Contains(out, "starting fixmill") {
		t.Errorf("expected startup log, got:\n%s", out)
	}
	if !strings.Contains(out, "shutting down") {
		t.Errorf("expected shutdown log, got:\n%s", out)
	}
}