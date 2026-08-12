package create

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
)

type fakeCognito struct {
	listUsersOut       *cognitoidentityprovider.ListUsersOutput
	listUsersErr       error
	adminCreateUserOut *cognitoidentityprovider.AdminCreateUserOutput
	adminCreateUserErr error
	adminSetPassErr    error
}

func (f *fakeCognito) AdminCreateUser(_ context.Context, _ *cognitoidentityprovider.AdminCreateUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminCreateUserOutput, error) {
	return f.adminCreateUserOut, f.adminCreateUserErr
}

func (f *fakeCognito) AdminSetUserPassword(_ context.Context, _ *cognitoidentityprovider.AdminSetUserPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminSetUserPasswordOutput, error) {
	return &cognitoidentityprovider.AdminSetUserPasswordOutput{}, f.adminSetPassErr
}

func (f *fakeCognito) ListUsers(_ context.Context, _ *cognitoidentityprovider.ListUsersInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error) {
	if f.listUsersOut != nil || f.listUsersErr != nil {
		return f.listUsersOut, f.listUsersErr
	}
	return &cognitoidentityprovider.ListUsersOutput{}, nil
}

func TestCreateValidationFailure(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Method:  "POST",
		Path:    "/users",
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"","lastName":"","email":"bad","password":"123"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp.StatusCode)
	}
}

func TestCreateMalformedJSONReturns400(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Method:  "POST",
		Path:    "/users",
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John",`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp.StatusCode)
	}
}

func TestCreateConflict(t *testing.T) {
	h := NewHandler(&fakeCognito{
		listUsersOut: &cognitoidentityprovider.ListUsersOutput{
			Users: []types.UserType{{}},
		},
	}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Method:  "POST",
		Path:    "/users",
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John","lastName":"Doe","email":"john.doe@example.com","password":"Password1"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 got %d", resp.StatusCode)
	}
}

func TestCreateSuccess(t *testing.T) {
	now := time.Now().UTC()
	h := NewHandler(&fakeCognito{
		adminCreateUserOut: &cognitoidentityprovider.AdminCreateUserOutput{
			User: &types.UserType{UserCreateDate: &now},
		},
	}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Method:  "POST",
		Path:    "/users",
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John","lastName":"Doe","email":"john.doe@example.com","password":"Password1"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 got %d", resp.StatusCode)
	}
	if resp.Headers["Location"] == "" {
		t.Fatal("expected location header")
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := body["password"]; ok {
		t.Fatal("password must not be present")
	}
}

type listErr struct{}

func (listErr) Error() string { return "boom" }

func TestCreateReturnsUnhandledError(t *testing.T) {
	h := NewHandler(&fakeCognito{listUsersErr: errors.New("boom")}, "pool", slog.Default())
	_, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John","lastName":"Doe","email":"john.doe@example.com","password":"Password1"}`,
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
