package update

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
	getOut    *cognitoidentityprovider.AdminGetUserOutput
	getErr    error
	updateErr error
	listOut   *cognitoidentityprovider.ListUsersOutput
}

func (f *fakeCognito) AdminGetUser(_ context.Context, _ *cognitoidentityprovider.AdminGetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.getOut != nil {
		return f.getOut, nil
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

func (f *fakeCognito) AdminUpdateUserAttributes(_ context.Context, _ *cognitoidentityprovider.AdminUpdateUserAttributesInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminUpdateUserAttributesOutput, error) {
	return &cognitoidentityprovider.AdminUpdateUserAttributesOutput{}, f.updateErr
}

func (f *fakeCognito) ListUsers(_ context.Context, _ *cognitoidentityprovider.ListUsersInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error) {
	if f.listOut != nil {
		return f.listOut, nil
	}
	return &cognitoidentityprovider.ListUsersOutput{}, nil
}

func TestUpdateValidation(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "bad"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp.StatusCode)
	}
}

func TestUpdateMalformedJSON(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"email":`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp.StatusCode)
	}
}

func TestUpdateConflict(t *testing.T) {
	email := "jane@example.com"
	h := NewHandler(&fakeCognito{
		listOut: &cognitoidentityprovider.ListUsersOutput{
			Users: []types.UserType{{Username: str("different-id")}},
		},
	}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"email":"` + email + `"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 got %d", resp.StatusCode)
	}
}

func TestUpdateNotFound(t *testing.T) {
	h := NewHandler(&fakeCognito{getErr: apiErr{code: "UserNotFoundException"}}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"email":"jane@example.com"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404 got %d", resp.StatusCode)
	}
}

func TestUpdateSuccess(t *testing.T) {
	h := NewHandler(&fakeCognito{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"firstName":"Jane"}`,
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
func str(v string) *string                     { return &v }
