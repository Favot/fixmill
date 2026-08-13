package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// newServeCmd builds the `fixmill serve` subcommand.
//
// Behaviour: log a startup line via slog, then block until SIGINT/SIGTERM
// or the cobra command's context is cancelled. The latter is the test seam
// — tests pre-cancel the context so serve returns immediately without
// actually trapping signals.
//
// The HTTP server itself lands in #12. For now `serve` proves the cobra
// subcommand pattern and the slog wiring end-to-end.
func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the fixmill daemon",
		Long: "Serve starts the fixmill daemon: webhook receiver, job worker, " +
			"and HTTP server. Blocks until SIGINT/SIGTERM.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			// Translate OS signals into context cancellation. signal.NotifyContext
			// returns a child context that's cancelled when either the parent
			// fires Done or one of the listed signals arrives.
			ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			slog.Info("starting fixmill", "component", "serve")
			<-ctx.Done()
			slog.Info("shutting down", "reason", ctx.Err().Error())
			return nil
		},
	}
}