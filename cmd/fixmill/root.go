package main

import "github.com/spf13/cobra"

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