![](icon.png)

# app

Easy orchestration and management of services at runtime!

## Usage Example

```go
package main

import (
	"context"
	"fmt"

	"github.com/lukejoshuapark/app"
)

func main() {
	app.Run(&App{})
}

// --

type App struct{}

func (a *App) Services(ctx context.Context) ([]app.Service, error) {
	return []app.Service{
		NewWaitingService(),
	}, nil
}

// --

type WaitingService struct{}

var _ app.Service = &WaitingService{}

func NewWaitingService() *WaitingService {
	return &WaitingService{}
}

func (s *WaitingService) Run(ctx context.Context) error {
	fmt.Println("I'm just going to sit here until the application terminates...")
	<-ctx.Done()

	fmt.Println("Goodbye!")
	return nil
}
```

## Behavior

This module provides a lightweight but powerful runtime service management
layer.  It has two concepts:

- `App` - A type that implements the `Services` method.  It simply constructs
and returns all the runtime services that make up the application.

- `Service` An actual runtime service.  A service can do whatever it likes, as
long as it:

	- Returns a nil error as soon as possible when the context provided to it
	ends.

	- Returns an error when something unrecoverable occurs.

Passing your implementation of `app.App` to `app.Run` starts the application.
The runtime layer handles termination signals by cancelling the context provided
to each service.

## Cleaning Up

Resources created in `Services` often need releasing once the application has
stopped.  Wrap each cleanup action in a `ShutdownService` and return it
alongside your other services:

```go
func (a *App) Services(ctx context.Context) ([]app.Service, error) {
	db, err := sql.Open("postgres", a.dsn)
	if err != nil {
		return nil, err
	}

	cache, err := NewCache(a.cacheAddr)
	if err != nil {
		db.Close()
		return nil, err
	}

	return []app.Service{
		app.NewShutdownService(5*time.Second, func(ctx context.Context) error {
			return db.Close()
		}),
		app.NewShutdownService(5*time.Second, cache.Shutdown),
		NewAPIService(db, cache),
	}, nil
}
```

Shutdown actions only run after every other service has returned, so nothing
is still using the resources they release.  They run concurrently, in no
particular order.  Each action receives a context that ends after the timeout
given to `NewShutdownService`, and should return as soon as possible once it
does.  Any errors they return, including panics, are joined into
the error returned by `app.Run`.

If `Services` returns an error, no shutdown actions run, so release anything
already created before returning the error.

---

Icons made by [justicon](https://www.flaticon.com/authors/justicon) from
[www.flaticon.com](https://www.flaticon.com/).
