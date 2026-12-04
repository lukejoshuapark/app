package app

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lukejoshuapark/test"
	"github.com/lukejoshuapark/test/is"
)

func TestShutdownServiceRunsActionWhenContextEnds(t *testing.T) {
	// Arrange.
	var ran atomic.Bool
	s := NewShutdownService(func() error { ran.Store(true); return nil })
	ctx, cancel := context.WithCancel(context.Background())

	// Act.
	go func() {
		time.Sleep(50 * time.Millisecond)
		test.That(t, ran.Load(), is.False)
		cancel()
	}()

	err := s.Run(ctx)

	// Assert.
	test.That(t, err, is.Nil)
	test.That(t, ran.Load(), is.True)
}

func TestShutdownServiceReturnsPanicAsError(t *testing.T) {
	// Arrange.
	s := NewShutdownService(func() error { panic("cleanup panicked") })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act.
	err := s.Run(ctx)

	// Assert.
	test.That(t, err, is.NotNil)
	test.That(t, strings.HasPrefix(err.Error(), "shutdown panic: cleanup panicked"), is.True)
}

func TestRunShutdownServicesWaitForOtherServicesToStop(t *testing.T) {
	// Arrange.
	var serviceStopped atomic.Bool
	var stoppedBeforeCleanup atomic.Bool

	shutdown := NewShutdownService(func() error {
		stoppedBeforeCleanup.Store(serviceStopped.Load())
		return nil
	})

	slow := ServiceFunc(func(ctx context.Context) error {
		<-ctx.Done()
		time.Sleep(100 * time.Millisecond)
		serviceStopped.Store(true)
		return nil
	})

	// Put the shutdown service first to show ordering doesn't matter.
	app, ctx, cancel := SetupRunTest(false, []Service{shutdown, slow})

	// Act.
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := runInContext(ctx, cancel, app)

	// Assert.
	test.That(t, err, is.Nil)
	test.That(t, stoppedBeforeCleanup.Load(), is.True)
}

func TestRunShutdownServicesAfterServiceError(t *testing.T) {
	// Arrange.
	cleanedUp := false
	services := []Service{
		NewShutdownService(func() error { cleanedUp = true; return nil }),
		NewTimeoutService("Timeout1", 50*time.Millisecond),
	}

	app, ctx, cancel := SetupRunTest(false, services)

	// Act.
	err := runInContext(ctx, cancel, app)

	// Assert.
	test.That(t, cleanedUp, is.True)
	test.That(t, err, is.NotNil)
	test.That(t, err.Error(), is.EqualTo("timeout ended"))
}

func TestRunJoinsTerminationAndShutdownErrors(t *testing.T) {
	// Arrange.
	services := []Service{
		NewShutdownService(func() error { return errors.New("first failed") }),
		NewShutdownService(func() error { return errors.New("second failed") }),
		NewTimeoutService("Timeout1", 50*time.Millisecond),
	}

	app, ctx, cancel := SetupRunTest(false, services)

	// Act.
	err := runInContext(ctx, cancel, app)

	// Assert.
	test.That(t, err, is.NotNil)
	test.That(t, strings.HasPrefix(err.Error(), "timeout ended\n"), is.True)
	test.That(t, strings.Contains(err.Error(), "first failed"), is.True)
	test.That(t, strings.Contains(err.Error(), "second failed"), is.True)
}

func TestRunWithOnlyShutdownServiceWaitsForContext(t *testing.T) {
	// Arrange.
	var cleanedUp atomic.Bool
	services := []Service{
		NewShutdownService(func() error { cleanedUp.Store(true); return nil }),
	}

	app, ctx, cancel := SetupRunTest(false, services)

	// Act.
	go func() {
		time.Sleep(50 * time.Millisecond)
		test.That(t, cleanedUp.Load(), is.False)
		cancel()
	}()

	err := runInContext(ctx, cancel, app)

	// Assert.
	test.That(t, err, is.Nil)
	test.That(t, cleanedUp.Load(), is.True)
}

// --

type ServiceFunc func(ctx context.Context) error

func (f ServiceFunc) Run(ctx context.Context) error {
	return f(ctx)
}
