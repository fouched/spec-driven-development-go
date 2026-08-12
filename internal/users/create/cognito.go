package create

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/smithy-go"
	"github.com/google/uuid"
)

type CognitoAPI interface {
	AdminCreateUser(ctx context.Context, params *cognitoidentityprovider.AdminCreateUserInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminCreateUserOutput, error)
	AdminSetUserPassword(ctx context.Context, params *cognitoidentityprovider.AdminSetUserPasswordInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.AdminSetUserPasswordOutput, error)
	ListUsers(ctx context.Context, params *cognitoidentityprovider.ListUsersInput, optFns ...func(*cognitoidentityprovider.Options)) (*cognitoidentityprovider.ListUsersOutput, error)
}

func CreateUserInCognito(ctx context.Context, client CognitoAPI, userPoolID string, req CreateUserRequest) (User, error) {
	exists, err := emailExists(ctx, client, userPoolID, req.Email)
	if err != nil {
		return User{}, err
	}
	if exists {
		return User{}, conflictErr{message: "Email address already in use"}
	}

	id := uuid.NewString()
	createOut, err := client.AdminCreateUser(ctx, &cognitoidentityprovider.AdminCreateUserInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(id),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("given_name"), Value: aws.String(req.FirstName)},
			{Name: aws.String("family_name"), Value: aws.String(req.LastName)},
			{Name: aws.String("email"), Value: aws.String(req.Email)},
			{Name: aws.String("email_verified"), Value: aws.String("true")},
		},
		MessageAction: types.MessageActionTypeSuppress,
	})
	if err != nil {
		if apiErrorCode(err) == "UsernameExistsException" {
			return User{}, conflictErr{message: "Email address already in use"}
		}
		return User{}, err
	}

	_, err = client.AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{
		UserPoolId: aws.String(userPoolID),
		Username:   aws.String(id),
		Password:   aws.String(req.Password),
		Permanent:  true,
	})
	if err != nil {
		return User{}, err
	}

	createdAt := time.Now().UTC().Format(time.RFC3339)
	if createOut.User != nil && createOut.User.UserCreateDate != nil {
		createdAt = createOut.User.UserCreateDate.UTC().Format(time.RFC3339)
	}

	return User{
		ID:        id,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		CreatedAt: createdAt,
	}, nil
}

func emailExists(ctx context.Context, client CognitoAPI, userPoolID, email string) (bool, error) {
	out, err := client.ListUsers(ctx, &cognitoidentityprovider.ListUsersInput{
		UserPoolId: aws.String(userPoolID),
		Filter:     aws.String(fmt.Sprintf(`email = "%s"`, email)),
		Limit:      aws.Int32(1),
	})
	if err != nil {
		return false, err
	}
	return len(out.Users) > 0, nil
}

func apiErrorCode(err error) string {
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return ""
	}
	return apiErr.ErrorCode()
}
