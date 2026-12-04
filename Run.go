package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
)

// Run runs the provided App.  Should be called directly in main.
func Run(app App) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if err := runInContext(ctx, stop, app); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

func runInContext(ctx context.Context, stop context.CancelFunc, app App) error {
	// Get the services we'll be running.  If there aren't any, we just stop
	// here.
	services, err := app.Services(ctx)
	if err != nil {
		return err
	}

	if len(services) < 1 {
		return nil
	}

	// Split out the shutdown services.  They get their own context that only
	// ends once every other service has returned.
	var regular, shutdown []Service
	for _, service := range services {
		if _, ok := service.(*ShutdownService); ok {
			shutdown = append(shutdown, service)
		} else {
			regular = append(regular, service)
		}
	}

	shutdownCtx, endShutdown := context.WithCancel(context.Background())
	defer endShutdown()

	// Start the services and prepare channels for their error results.
	serviceCount := len(regular)
	errc := make(chan error, serviceCount)
	for _, service := range regular {
		startService(ctx, errc, service)
	}

	shutdownErrc := make(chan error, len(shutdown))
	for _, service := range shutdown {
		startService(shutdownCtx, shutdownErrc, service)
	}

	// Wait for our first error, or the context to end.  If we receive an error
	// first, we store it so we can report it as the originating fault, then we
	// cancel the context.  If the context ends first, we're doing a graceful
	// shutdown.
	var terminationError error
	errorCount := 0

	select {
	case <-ctx.Done():
	case err := <-errc:
		terminationError = err
		errorCount++
		stop()
	}

	// Receive all the errors to ensure all the services have shutdown.
	for errorCount < serviceCount {
		<-errc
		errorCount++
	}

	// Every other service has stopped, so let the shutdown services run their
	// actions and wait for them to finish.
	endShutdown()
	errs := []error{terminationError}
	for range shutdown {
		errs = append(errs, <-shutdownErrc)
	}

	// Return the termination error, if there was one, joined with any errors
	// from the shutdown services.
	return errors.Join(errs...)
}

func startService(ctx context.Context, errc chan<- error, service Service) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errc <- fmt.Errorf("service panic: %v\n\n%v", r, debug.Stack())
			}
		}()

		errc <- service.Run(ctx)
	}()
}
