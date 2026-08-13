package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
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
	logs := captureLogs(t)

	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cmd.SetContext(ctx)
	cmd.SetArgs([]string{"serve"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute(serve) with cancelled context: %v", err)
	}

	outStr := logs.String()
	if !strings.Contains(outStr, "starting fixmill") {
		t.Errorf("expected startup log, got:\n%s", outStr)
	}
	if !strings.Contains(outStr, "shutting down") {
		t.Errorf("expected shutdown log, got:\n%s", outStr)
	}
}

func TestServe_HealthzRespondsAndShutsDownCleanly(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	logs := captureLogs(t)

	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cmd.SetContext(ctx)
	cmd.SetArgs([]string{"serve", "--addr", addr})

	runErr := make(chan error, 1)
	go func() {
		runErr <- cmd.Execute()
	}()

	url := fmt.Sprintf("http://%s/healthz", addr)
	readyDeadline := time.Now().Add(2 * time.Second)
	var ready bool
	for time.Now().Before(readyDeadline) {
		if resp, err := http.Get(url); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		t.Fatalf("server did not respond on %s within deadline; logs:\n%s", url, logs.String())
	}

	cancel()

	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Execute returned error after cancel: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("Execute did not return within 5s of cancel")
	}

	logStr := logs.String()
	for _, want := range []string{"starting fixmill", "shutting down"} {
		if !strings.Contains(logStr, want) {
			t.Errorf("expected log to contain %q, got:\n%s", want, logStr)
		}
	}
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}