package contract

import (
	"os"
	"strings"
	"testing"
)

func TestTemplateWiringAndIAMScope(t *testing.T) {
	raw, err := os.ReadFile("../../../template.yaml")
	if err != nil {
		t.Fatalf("read template.yaml: %v", err)
	}
	content := string(raw)
	required := []string{
		"Method: POST",
		"Path: /users",
		"Method: GET",
		"Path: /users/{userId}",
		"Method: PATCH",
		"Method: DELETE",
		"Authorizer: CognitoJwtAuthorizer",
		"IdentitySource: $request.header.Authorization",
		"cognito-idp:AdminCreateUser",
		"cognito-idp:AdminSetUserPassword",
		"cognito-idp:AdminGetUser",
		"cognito-idp:AdminUpdateUserAttributes",
		"cognito-idp:AdminDeleteUser",
	}
	for _, token := range required {
		if !strings.Contains(content, token) {
			t.Fatalf("template missing required token: %s", token)
		}
	}
}
