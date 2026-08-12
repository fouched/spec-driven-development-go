package dispatcher

import (
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

func AdaptEvent(event events.APIGatewayV2HTTPRequest) RouteContext {
	method := strings.ToUpper(event.RequestContext.HTTP.Method)
	path := event.RawPath
	if path == "" {
		path = event.RequestContext.HTTP.Path
	}
	headers := map[string]string{}
	for k, v := range event.Headers {
		headers[strings.ToLower(k)] = v
	}

	ctx := RouteContext{
		Method:     method,
		Path:       path,
		PathParams: map[string]string{},
		Headers:    headers,
		Body:       event.Body,
		RequestID:  event.RequestContext.RequestID,
	}

	if event.PathParameters != nil {
		for k, v := range event.PathParameters {
			ctx.PathParams[k] = v
		}
	}
	if ctx.PathParams["userId"] == "" && strings.HasPrefix(path, "/users/") {
		ctx.PathParams["userId"] = strings.TrimPrefix(path, "/users/")
	}
	return ctx
}
