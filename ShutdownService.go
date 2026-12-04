package app

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"
)

// ShutdownService is a Service that runs a single cleanup action once the
// application is shutting down.
//
// When ShutdownServices are returned from App.Services, Run only starts their
// actions after every other service has returned, so nothing is still using
// the resources they release.  The actions run concurrently, in no particular
// order.
//
// If App.Services returns an error, no ShutdownService actions run.  Release
// anything already created yourself before returning the error.
type ShutdownService struct {
	timeout time.Duration
	action  func(ctx context.Context) error
}

var _ Service = &ShutdownService{}

// NewShutdownService creates a ShutdownService that runs action when the
// application shuts down.  The context passed to action ends after timeout, and
// action should return as soon as possible once it does.
func NewShutdownService(timeout time.Duration, action func(ctx context.Context) error) *ShutdownService {
	return &ShutdownService{timeout: timeout, action: action}
}

// Run waits for ctx to end, then runs the action with a context that ends
// after the service's timeout.  A panic in the action is returned as an error.
func (s *ShutdownService) Run(ctx context.Context) (err error) {
	<-ctx.Done()

	actionCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("shutdown panic: %v\n\n%v", r, debug.Stack())
		}
	}()

	return s.action(actionCtx)
}
