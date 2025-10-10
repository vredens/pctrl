package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/vredens/pctrl/process"
	"gitlab.com/vredens/go-logger/v2"
)

// ProcessController interface.
type ProcessController interface {
	LastCommand() int
}

// MaintenanceServer creates a dummy HTTP server for serving healthcheck requests.
type MaintenanceServer struct {
	server *echo.Echo
	addr   string
	state  int32
}

// Stop is obvious.
func (api *MaintenanceServer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := api.server.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("unexpected error shutting down server: %w", err)
	}

	return nil
}

// Start is obvious.
func (api *MaintenanceServer) Start() error {
	if !atomic.CompareAndSwapInt32(&api.state, process.StateReady, process.StateRunning) {
		return fmt.Errorf("can not start a process, invalid state")
	}

	if err := api.server.Start(api.addr); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("unexpected error shutting down server: %w", err)
	}

	return nil
}

// Kill is obvious.
func (api *MaintenanceServer) Kill() {
	if err := api.Stop(); err != nil {
		logger.WithTags(logger.ERROR).Write("failed to properly shutdown API: %s", err)
	}
}

var (
	httpMaintenanceResponse = []byte(`{"status":"stopped"}`)
)

// NewMaintenanceServer is obvious.
func NewMaintenanceServer(bindAddr string, pctrl ProcessController) *MaintenanceServer {
	server := echo.New()
	web := &MaintenanceServer{
		server: server,
		addr:   bindAddr,
		state:  process.StateReady,
	}
	server.HideBanner = true
	server.Logger.SetOutput(io.Discard)
	server.Pre(NewEchoMiddleware(pctrl))

	return web
}

// NewEchoMiddleware creates a middleware for maintenance mode which checks the process controller's last state before an HTTP request.
func NewEchoMiddleware(pctrl ProcessController) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			if int32(pctrl.LastCommand()) != process.CommandStart {
				if ctx.Path() == "/_/health" || ctx.Request().URL.String() == "/_/health" {
					return ctx.JSONBlob(http.StatusOK, httpMaintenanceResponse)
				}
				return ctx.JSONBlob(http.StatusServiceUnavailable, httpMaintenanceResponse)
			}
			return next(ctx)
		}
	}
}
