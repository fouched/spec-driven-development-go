package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
	awsx "github.com/fouched/spec-driven-development-go/internal/shared/aws"
	createpkg "github.com/fouched/spec-driven-development-go/internal/users/create"
	deletepkg "github.com/fouched/spec-driven-development-go/internal/users/delete"
	getpkg "github.com/fouched/spec-driven-development-go/internal/users/get"
	updatepkg "github.com/fouched/spec-driven-development-go/internal/users/update"
)

func TestUsersCognitoIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("integration test disabled; set RUN_INTEGRATION=1 and Cognito env vars to run")
	}
	if os.Getenv("USER_POOL_ID") == "" || os.Getenv("AWS_REGION") == "" {
		t.Skip("missing USER_POOL_ID or AWS_REGION")
	}

	ctx := context.Background()
	userPoolID := os.Getenv("USER_POOL_ID")
	region := os.Getenv("AWS_REGION")
	client, err := awsx.NewCognitoClient(ctx, region)
	if err != nil {
		t.Fatalf("new cognito client: %v", err)
	}

	logger := slog.Default()
	createH := createpkg.NewHandler(client, userPoolID, logger)
	getH := getpkg.NewHandler(client, userPoolID, logger)
	updateH := updatepkg.NewHandler(client, userPoolID, logger)
	deleteH := deletepkg.NewHandler(client, userPoolID, logger)

	email := fmt.Sprintf("integ-%d-%d@example.com", os.Getpid(), time.Now().UnixNano())

	createResp, err := createH.Handle(ctx, dispatcher.RouteContext{
		Method:  http.MethodPost,
		Path:    "/users",
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"Integ","lastName":"User","email":"` + email + `","password":"Password1"}`,
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if createResp.StatusCode != 201 {
		t.Fatalf("expected 201 got %d body=%s", createResp.StatusCode, createResp.Body)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(createResp.Body), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created user id")
	}

	getResp, err := getH.Handle(ctx, dispatcher.RouteContext{
		Method:     http.MethodGet,
		Path:       "/users/" + created.ID,
		PathParams: map[string]string{"userId": created.ID},
	})
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if getResp.StatusCode != 200 {
		t.Fatalf("expected 200 got %d body=%s", getResp.StatusCode, getResp.Body)
	}

	updateResp, err := updateH.Handle(ctx, dispatcher.RouteContext{
		Method:     http.MethodPatch,
		Path:       "/users/" + created.ID,
		PathParams: map[string]string{"userId": created.ID},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"firstName":"Integrated"}`,
	})
	if err != nil {
		t.Fatalf("update user: %v", err)
	}
	if updateResp.StatusCode != 200 {
		t.Fatalf("expected 200 got %d body=%s", updateResp.StatusCode, updateResp.Body)
	}

	deleteResp, err := deleteH.Handle(ctx, dispatcher.RouteContext{
		Method:     http.MethodDelete,
		Path:       "/users/" + created.ID,
		PathParams: map[string]string{"userId": created.ID},
	})
	if err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if deleteResp.StatusCode != 204 {
		t.Fatalf("expected 204 got %d body=%s", deleteResp.StatusCode, deleteResp.Body)
	}
}
