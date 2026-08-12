package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/fouched/spec-driven-development-go/internal/dispatcher"
	awsx "github.com/fouched/spec-driven-development-go/internal/shared/aws"
	"github.com/fouched/spec-driven-development-go/internal/shared/logx"
	"github.com/fouched/spec-driven-development-go/internal/users/create"
	"github.com/fouched/spec-driven-development-go/internal/users/delete"
	"github.com/fouched/spec-driven-development-go/internal/users/get"
	"github.com/fouched/spec-driven-development-go/internal/users/update"
)

type config struct {
	userPoolID     string
	userPoolClient string
	region         string
	stage          string
	logLevel       string
}

func loadConfig() config {
	return config{
		userPoolID:     os.Getenv("USER_POOL_ID"),
		userPoolClient: os.Getenv("USER_POOL_CLIENT_ID"),
		region:         os.Getenv("AWS_REGION"),
		stage:          os.Getenv("STAGE"),
		logLevel:       os.Getenv("LOG_LEVEL"),
	}
}

func main() {
	ctx := context.Background()
	cfg := loadConfig()
	if cfg.userPoolID == "" || cfg.region == "" {
		log.Fatal("missing required configuration: USER_POOL_ID and AWS_REGION")
	}

	logger := logx.New(cfg.logLevel)
	cognitoClient, err := awsx.NewCognitoClient(ctx, cfg.region)
	if err != nil {
		log.Fatal(err)
	}

	createHandler := create.NewHandler(cognitoClient, cfg.userPoolID, logger)
	getHandler := get.NewHandler(cognitoClient, cfg.userPoolID, logger)
	updateHandler := update.NewHandler(cognitoClient, cfg.userPoolID, logger)
	deleteHandler := delete.NewHandler(cognitoClient, cfg.userPoolID, logger)
	r := dispatcher.New(logger, createHandler, getHandler, updateHandler, deleteHandler)

	lambda.Start(func(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
		return r.Handle(ctx, req)
	})
}
