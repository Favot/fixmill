package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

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

			ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			slog.Info("starting fixmill", "component", "serve")
			<-ctx.Done()
			slog.Info("shutting down", "reason", ctx.Err().Error())
			return nil
		},
	}
}