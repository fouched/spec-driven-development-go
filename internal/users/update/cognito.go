package update

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/smithy-go"
)

type CognitoAPI interface {
	AdminGetUser(ctx context.Context, params *cognitoidentityprovider.AdminGetUserInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminGetUserOutput, error)
	AdminUpdateUserAttributes(ctx context.Context, params *cognitoidentityprovider.AdminUpdateUserAttributesInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminUpdateUserAttributesOutput, error)
	ListUsers(ctx context.Context, params *cognitoidentityprovider.ListUsersInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error)
}

func UpdateUserInCognito(ctx context.Context, client CognitoAPI, userPoolID, userID string, req UpdateUserRequest) (User, error) {
	current, err := client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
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

	if req.Email != nil {
		exists, err := emailExists(ctx, client, userPoolID, *req.Email, userID)
		if err != nil {
			return User{}, err
		}
		if exists {
			return User{}, conflictErr{message: "Email address already in use"}
		}
	}

	attrs := make([]types.AttributeType, 0, 3)
	if req.FirstName != nil {
		attrs = append(attrs, types.AttributeType{Name: aws.String("given_name"), Value: req.FirstName})
	}
	if req.LastName != nil {
		attrs = append(attrs, types.AttributeType{Name: aws.String("family_name"), Value: req.LastName})
	}
	if req.Email != nil {
		attrs = append(attrs, types.AttributeType{Name: aws.String("email"), Value: req.Email})
	}
	if len(attrs) > 0 {
		if _, err := client.AdminUpdateUserAttributes(ctx, &cognitoidentityprovider.AdminUpdateUserAttributesInput{
			UserPoolId:     aws.String(userPoolID),
			Username:       aws.String(userID),
			UserAttributes: attrs,
		}); err != nil {
			return User{}, err
		}
	}

	updated, err := client.AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(userID),
	})
	if err != nil {
		return User{}, err
	}
	return mapUser(userID, updated, current), nil
}

func mapUser(userID string, updated, current *cognitoidentityprovider.AdminGetUserOutput) User {
	user := mapFromOutput(userID, current)
	if updated != nil {
		user = mapFromOutput(userID, updated)
	}
	return user
}

func mapFromOutput(userID string, out *cognitoidentityprovider.AdminGetUserOutput) User {
	attrs := map[string]string{}
	for _, a := range out.UserAttributes {
		if a.Name != nil && a.Value != nil {
			attrs[*a.Name] = *a.Value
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

func emailExists(ctx context.Context, client CognitoAPI, userPoolID, email, excludeUserID string) (bool, error) {
	out, err := client.ListUsers(ctx, &cognitoidentityprovider.ListUsersInput{
		UserPoolId: aws.String(userPoolID),
		Filter:     aws.String(fmt.Sprintf(`email = "%s"`, email)),
		Limit:      aws.Int32(10),
	})
	if err != nil {
		return false, err
	}
	for _, u := range out.Users {
		if u.Username != nil && *u.Username != excludeUserID {
			return true, nil
		}
	}
	return false, nil
}
