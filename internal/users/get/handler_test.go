package get

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/smithy-go"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
)

type fakeCognito struct {
	out *cognitoidentityprovider.AdminGetUserOutput
	err error
}

func (f *fakeCognito) AdminGetUser(_ context.Context, _ *cognitoidentityprovider.AdminGetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	if f.out != nil || f.err != nil {
		return f.out, f.err
	}
	now := time.Now().UTC()
	return &cognitoidentityprovider.AdminGetUserOutput{
		UserCreateDate: &now,
		UserAttributes: []types.AttributeType{
			{Name: str("given_name"), Value: str("John")},
			{Name: str("family_name"), Value: str("Doe")},
			{Name: str("email"), Value: str("john.doe@example.com")},
		},
	}, nil
}

func TestGetValidation(t *testing.T) {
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

func TestGetNotFound(t *testing.T) {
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

func TestGetSuccess(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 got %d", resp.StatusCode)
	}
}

type apiErr struct{ code string }

func (e apiErr) Error() string                 { return e.code }
func (e apiErr) ErrorCode() string             { return e.code }
func (e apiErr) ErrorMessage() string          { return e.code }
func (e apiErr) ErrorFault() smithy.ErrorFault { return smithy.FaultClient }

func str(v string) *string { return &v }
