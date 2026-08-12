package contract

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
	createpkg "github.com/fouched/spec-driven-development-go/internal/users/create"
	deletepkg "github.com/fouched/spec-driven-development-go/internal/users/delete"
	getpkg "github.com/fouched/spec-driven-development-go/internal/users/get"
	updatepkg "github.com/fouched/spec-driven-development-go/internal/users/update"
	"log/slog"
)

type createClient struct {
	listUsers *cognitoidentityprovider.ListUsersOutput
}

func (c *createClient) AdminCreateUser(_ context.Context, _ *cognitoidentityprovider.AdminCreateUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminCreateUserOutput, error) {
	now := time.Now().UTC()
	return &cognitoidentityprovider.AdminCreateUserOutput{
		User: &types.UserType{UserCreateDate: &now},
	}, nil
}
func (c *createClient) AdminSetUserPassword(_ context.Context, _ *cognitoidentityprovider.AdminSetUserPasswordInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminSetUserPasswordOutput, error) {
	return &cognitoidentityprovider.AdminSetUserPasswordOutput{}, nil
}
func (c *createClient) ListUsers(_ context.Context, _ *cognitoidentityprovider.ListUsersInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error) {
	if c.listUsers != nil {
		return c.listUsers, nil
	}
	return &cognitoidentityprovider.ListUsersOutput{}, nil
}

type getClient struct{}

func (g *getClient) AdminGetUser(_ context.Context, input *cognitoidentityprovider.AdminGetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	now := time.Now().UTC()
	return &cognitoidentityprovider.AdminGetUserOutput{
		Username:       input.Username,
		UserCreateDate: &now,
		UserAttributes: []types.AttributeType{
			{Name: str("given_name"), Value: str("John")},
			{Name: str("family_name"), Value: str("Doe")},
			{Name: str("email"), Value: str("john.doe@example.com")},
		},
	}, nil
}

type updateClient struct{}

func (u *updateClient) AdminGetUser(_ context.Context, input *cognitoidentityprovider.AdminGetUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error) {
	now := time.Now().UTC()
	return &cognitoidentityprovider.AdminGetUserOutput{
		Username:       input.Username,
		UserCreateDate: &now,
		UserAttributes: []types.AttributeType{
			{Name: str("given_name"), Value: str("Jane")},
			{Name: str("family_name"), Value: str("Doe")},
			{Name: str("email"), Value: str("jane.doe@example.com")},
		},
	}, nil
}
func (u *updateClient) AdminUpdateUserAttributes(_ context.Context, _ *cognitoidentityprovider.AdminUpdateUserAttributesInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminUpdateUserAttributesOutput, error) {
	return &cognitoidentityprovider.AdminUpdateUserAttributesOutput{}, nil
}
func (u *updateClient) ListUsers(_ context.Context, _ *cognitoidentityprovider.ListUsersInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error) {
	return &cognitoidentityprovider.ListUsersOutput{}, nil
}

type deleteClient struct{}

func (d *deleteClient) AdminDeleteUser(_ context.Context, _ *cognitoidentityprovider.AdminDeleteUserInput, _ ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminDeleteUserOutput, error) {
	return &cognitoidentityprovider.AdminDeleteUserOutput{}, nil
}

func TestCreateContractResponseAndLocation(t *testing.T) {
	h := createpkg.NewHandler(&createClient{}, "pool", slog.Default())
	resp, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John","lastName":"Doe","email":"john.doe@example.com","password":"Password1"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 got %d", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Headers["Location"], "/users/") {
		t.Fatalf("missing Location header: %v", resp.Headers["Location"])
	}
	assertHasContentType(t, resp.Headers)
	var body map[string]any
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	for _, field := range []string{"id", "firstName", "lastName", "email", "createdAt"} {
		if _, ok := body[field]; !ok {
			t.Fatalf("missing field %s", field)
		}
	}
	if _, ok := body["password"]; ok {
		t.Fatal("password must not be returned")
	}
}

func TestValidationErrorsAndJSONContentType(t *testing.T) {
	h := createpkg.NewHandler(&createClient{}, "pool", slog.Default())

	resp1, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Headers: map[string]string{"content-type": "text/plain"},
		Body:    `{"firstName":"John"}`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp1.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp1.StatusCode)
	}
	assertHasContentType(t, resp1.Headers)
	assertValidationErrorShape(t, resp1.Body)

	resp2, err := h.Handle(context.Background(), dispatcher.RouteContext{
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John",`,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp2.StatusCode != 400 {
		t.Fatalf("expected 400 got %d", resp2.StatusCode)
	}
	assertHasContentType(t, resp2.Headers)
	assertValidationErrorShape(t, resp2.Body)
}

func TestAllEndpointsReturnApplicationJSON(t *testing.T) {
	createH := createpkg.NewHandler(&createClient{}, "pool", slog.Default())
	getH := getpkg.NewHandler(&getClient{}, "pool", slog.Default())
	updateH := updatepkg.NewHandler(&updateClient{}, "pool", slog.Default())
	deleteH := deletepkg.NewHandler(&deleteClient{}, "pool", slog.Default())

	createResp, err := createH.Handle(context.Background(), dispatcher.RouteContext{
		Headers: map[string]string{"content-type": "application/json"},
		Body:    `{"firstName":"John","lastName":"Doe","email":"john.doe@example.com","password":"Password1"}`,
	})
	if err != nil {
		t.Fatalf("create error: %v", err)
	}
	assertHasContentType(t, createResp.Headers)

	getResp, err := getH.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
	})
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	assertHasContentType(t, getResp.Headers)

	updateResp, err := updateH.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       `{"firstName":"Jane"}`,
	})
	if err != nil {
		t.Fatalf("update error: %v", err)
	}
	assertHasContentType(t, updateResp.Headers)

	deleteResp, err := deleteH.Handle(context.Background(), dispatcher.RouteContext{
		PathParams: map[string]string{"userId": "550e8400-e29b-41d4-a716-446655440000"},
	})
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}
	assertHasContentType(t, deleteResp.Headers)
}

func TestOpenAPISchemasPresent(t *testing.T) {
	raw, err := os.ReadFile("../../../users-api.yaml")
	if err != nil {
		t.Fatalf("read users-api.yaml: %v", err)
	}
	content := string(raw)
	for _, name := range []string{"ValidationError", "ConflictError", "UnauthorizedError", "NotFoundError"} {
		if !strings.Contains(content, name+":") {
			t.Fatalf("schema missing: %s", name)
		}
	}
}

func assertHasContentType(t *testing.T, headers map[string]string) {
	t.Helper()
	if headers["Content-Type"] != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", headers["Content-Type"])
	}
}

func assertValidationErrorShape(t *testing.T, body string) {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	errorsField, ok := payload["errors"].([]any)
	if !ok || len(errorsField) == 0 {
		t.Fatalf("expected validation errors array, got %v", payload["errors"])
	}
}

func str(v string) *string { return &v }
