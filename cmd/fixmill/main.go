// Package main is the fixmill CLI entrypoint.
//
// The cobra command tree is built by NewRootCmd (root.go). This file only
// does the three things every Go CLI binary has to do:
//
//  1. Set up structured logging (slog default handler).
//  2. Construct the root command.
//  3. Execute it, turning any returned error into a non-zero exit code.
//
// All real wiring (subcommands, flags) lives in sibling files in this
// package so each piece can be tested in isolation. Logging config lives
// here in main.go because it's a process-wide concern, not a command one.
package main

import (
	"log/slog"
	"os"
)

func main() {
	// Text handler on stderr at INFO. Structured (key=value) output that
	// compose / journald / any log shipper can parse without regex.
	// JSON handler is a one-line swap when we move to a log aggregator.
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	if err := NewRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}