package create

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
	"github.com/fouched/spec-driven-development-go/internal/shared/httpx"
)

type Handler struct {
	client     CognitoAPI
	userPoolID string
	logger     *slog.Logger
}

func NewHandler(client CognitoAPI, userPoolID string, logger *slog.Logger) *Handler {
	return &Handler{client: client, userPoolID: userPoolID, logger: logger}
}

func (h *Handler) Handle(ctx context.Context, routeCtx dispatcher.RouteContext) (events.APIGatewayV2HTTPResponse, error) {
	req, validationErr := ParseAndValidate(routeCtx)
	if validationErr != nil {
		return httpx.JSON(http.StatusBadRequest, validationErr, nil)
	}

	user, err := CreateUserInCognito(ctx, h.client, h.userPoolID, req)
	if err != nil {
		var cErr conflictErr
		if errors.As(err, &cErr) {
			return httpx.JSON(http.StatusConflict, NewConflictError(cErr.message), nil)
		}
		h.logger.Error("create user failed", "requestId", routeCtx.RequestID, "error", err.Error())
		return events.APIGatewayV2HTTPResponse{}, err
	}

	return httpx.JSON(http.StatusCreated, user, map[string]string{
		"Location": "/users/" + user.ID,
	})
}
