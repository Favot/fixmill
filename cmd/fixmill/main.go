// Package main is the fixmill CLI entrypoint.
//
// The cobra command tree is built by NewRootCmd (root.go). This file only
// does the two things every Go CLI binary has to do:
//
//  1. Construct the root command.
//  2. Execute it, turning any returned error into a non-zero exit code.
//
// All real wiring (subcommands, flags, slog setup) lives in sibling files
// in this package so each piece can be tested in isolation.
package main

import (
	"os"
)

func main() {
	if err := NewRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}