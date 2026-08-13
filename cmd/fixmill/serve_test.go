package main

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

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

func TestServe_LogsStartupAndExitsOnCancel(t *testing.T) {
	var logBuf bytes.Buffer
	prevLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))
	t.Cleanup(func() { slog.SetDefault(prevLogger) })

	cmd := NewRootCmd()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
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