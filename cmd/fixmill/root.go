package main

import "github.com/spf13/cobra"

// NewRootCmd builds the cobra command tree for the fixmill binary.
//
// It is the only seam tests use: each test calls NewRootCmd() to get a
// fresh *cobra.Command with isolated output buffers and argument state.
// That keeps tests independent — no shared globals, no os.Args poking.
//
// As the binary grows, subcommands are attached here:
//   - 10b: NewServeCmd()
//   - future: NewMigrateCmd(), NewVersionCmd(), …
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fixmill",
		Short: "fixmill — Sentry alerts → audited GitHub issues",
		Long: "fixmill ingests Sentry event_alert webhooks, runs a payload-only " +
			"LLM audit, and files deduplicated GitHub issues in the target repo.",
	}
	cmd.AddCommand(newServeCmd())
	return cmd
}