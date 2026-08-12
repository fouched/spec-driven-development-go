package get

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
	userID := routeCtx.PathParams["userId"]
	if validationErr := ValidateUserID(userID); validationErr != nil {
		return httpx.JSON(http.StatusBadRequest, validationErr, nil)
	}

	user, err := GetUserByID(ctx, h.client, h.userPoolID, userID)
	if err != nil {
		var nfErr notFoundErr
		if errors.As(err, &nfErr) {
			return httpx.JSON(http.StatusNotFound, NewNotFoundError(nfErr.message), nil)
		}
		h.logger.Error("get user failed", "requestId", routeCtx.RequestID, "error", err.Error())
		return events.APIGatewayV2HTTPResponse{}, err
	}
	return httpx.JSON(http.StatusOK, user, nil)
}
