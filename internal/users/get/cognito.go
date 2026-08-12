package get

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/smithy-go"
)

type CognitoAPI interface {
	AdminGetUser(ctx context.Context, params *cognitoidentityprovider.AdminGetUserInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error)
}

func GetUserByID(ctx context.Context, client CognitoAPI, userPoolID, userID string) (User, error) {
	out, err := client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(userID),
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "UserNotFoundException" {
			return User{}, notFoundErr{message: "User with ID " + userID + " not found"}
		}
		return User{}, err
	}

	return mapAdminGetUser(userID, out), nil
}

func mapAdminGetUser(userID string, out *cognitoidentityprovider.AdminGetUserOutput) User {
	attrs := make(map[string]string, len(out.UserAttributes))
	for _, attr := range out.UserAttributes {
		if attr.Name != nil && attr.Value != nil {
			attrs[*attr.Name] = *attr.Value
		}
	}
	createdAt := time.Now().UTC().Format(time.RFC3339)
	if out.UserCreateDate != nil {
		createdAt = out.UserCreateDate.UTC().Format(time.RFC3339)
	}
	return User{
		ID:        userID,
		FirstName: attrs["given_name"],
		LastName:  attrs["family_name"],
		Email:     attrs["email"],
		CreatedAt: createdAt,
	}
}
