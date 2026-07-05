package context

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

func SetupSignalContext() context.Context {
	ctx, cancelFunc := context.WithCancel(context.Background())
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		cancelFunc()
		<-sigs
		os.Exit(1)
	}()
	return ctx
}
