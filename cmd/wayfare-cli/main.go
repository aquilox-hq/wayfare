// Command wayfare-cli runs a saved collection without the app, so that its
// tests can decide whether a pipeline passes.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"wayfare/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// The first Ctrl C ends the run in order. After it, the signals act as usual
	// again, so that a second one quits at once.
	context.AfterFunc(ctx, stop)
	os.Exit(cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
