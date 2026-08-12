package delete

import (
	"context"
	"log/slog"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/smithy-go"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
)

type fakeCognito struct {
	err error
}

func (f *fakeCognito) AdminDeleteUser(_ context.Context, _ *cognitoidentityprovider.AdminDeleteUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminDeleteUserOutput, error) {
	return &cognitoidentityprovider.AdminDeleteUserOutput{}, f.err
}

func TestDeleteValidation(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "bad"},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp.StatusCode)
	}
}

func TestDeleteNotFound(t *testing.T) {
	h := NewHandler(&fakeCognito{err: apiErr{code: "UserNotFoundException"}}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 got %d", resp.StatusCode)
	}
}

func TestDeleteSuccess(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 204 {
		t.Fatalf("expected 204 got %d", resp.StatusCode)
	}
	if resp.Body != "" {
		t.Fatal("expected empty body")
	}
}

type apiErr struct{ code string }

func (e apiErr) Error() string                 { return e.code }
func (e apiErr) ErrorCode() string             { return e.code }
func (e apiErr) ErrorMessage() string          { return e.code }
func (e apiErr) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }
