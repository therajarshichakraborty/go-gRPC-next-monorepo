/*
API entry point.

Creates a context that is cancelled on SIGINT or SIGTERM and hands control to the
app package. Any startup or runtime failure is printed and exits with status 1 so
orchestrators can restart the process.
*/
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-grpc-next-monorepo/apps/api/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "api: %v\n", err)
		os.Exit(1)
	}
}
