package dispatcher

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fouched/spec-driven-development-go/internal/shared/httpx"
)

type RouteHandler interface {
	Handle(context.Context, RouteContext) (events.APIGatewayV2HTTPResponse, error)
}

type Dispatcher struct {
	logger *slog.Logger
	create RouteHandler
	get    RouteHandler
	update RouteHandler
	delete RouteHandler
}

func New(logger *slog.Logger, create, get, update, del RouteHandler) *Dispatcher {
	return &Dispatcher{
		logger: logger,
		create: create,
		get:    get,
		update: update,
		delete: del,
	}
}

func (d *Dispatcher) Handle(ctx context.Context, event events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	routeCtx := AdaptEvent(event)
	handler := d.match(routeCtx.Method, routeCtx.Path)
	if handler == nil {
		return httpx.JSON(http.StatusNotFound, map[string]string{
			"error":   "Not Found",
			"message": "route not found",
		}, nil)
	}

	resp, err := handler.Handle(ctx, routeCtx)
	if err != nil {
		d.logger.Error("unhandled error", "requestId", routeCtx.RequestID, "error", err.Error(), "method", routeCtx.Method, "path", routeCtx.Path)
		return httpx.JSON(http.StatusInternalServerError, map[string]string{
			"error":     "Internal Server Error",
			"message":   "unexpected error",
			"requestId": routeCtx.RequestID,
		}, nil)
	}
	return resp, nil
}

func (d *Dispatcher) match(method, path string) RouteHandler {
	switch {
	case method == http.MethodPost && path == "/users":
		return d.create
	case method == http.MethodGet && isUserPath(path):
		return d.get
	case method == http.MethodPatch && isUserPath(path):
		return d.update
	case method == http.MethodDelete && isUserPath(path):
		return d.delete
	default:
		return nil
	}
}

func isUserPath(path string) bool {
	return len(path) > len("/users/") && path[:len("/users/")] == "/users/"
}
