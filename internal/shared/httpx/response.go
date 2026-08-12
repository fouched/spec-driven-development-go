package httpx

import (
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

const contentTypeHeader = "application/json"

func JSON(statusCode int, body any, headers map[string]string) (events.APIGatewayV2HTTPResponse, error) {
	allHeaders := map[string]string{
		"Content-Type": contentTypeHeader,
	}
	for k, v := range headers {
		allHeaders[k] = v
	}

	if body == nil {
		return events.APIGatewayV2HTTPResponse{
			StatusCode: statusCode,
			Headers:    allHeaders,
			Body:       "",
		}, nil
	}

	raw, err := MarshalJSON(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{
			StatusCode: http.StatusInternalServerError,
			Headers:    allHeaders,
			Body:       `{"error":"Internal Server Error","message":"failed to serialize response"}`,
		}, err
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers:    allHeaders,
		Body:       string(raw),
	}, nil
}

func NoContent() (events.APIGatewayV2HTTPResponse, error) {
	return JSON(http.StatusNoContent, nil, nil)
}
