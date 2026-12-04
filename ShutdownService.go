package app

import (
	"context"
	"fmt"
	"runtime/debug"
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
	action func() error
}

var _ Service = &ShutdownService{}

// NewShutdownService creates a ShutdownService that runs action when the
// application shuts down.
func NewShutdownService(action func() error) *ShutdownService {
	return &ShutdownService{action: action}
}

// Run waits for ctx to end, then runs the action.  A panic in the action is
// returned as an error.
func (s *ShutdownService) Run(ctx context.Context) (err error) {
	<-ctx.Done()

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("shutdown panic: %v\n\n%v", r, debug.Stack())
		}
	}()

	return s.action()
}
