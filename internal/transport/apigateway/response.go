package apigateway

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

func tenantIDFromRequest(req events.APIGatewayV2HTTPRequest) (string, bool) {
	authorizer := req.RequestContext.Authorizer
	if authorizer == nil || authorizer.JWT == nil {
		return "", false
	}

	tenantID := strings.TrimSpace(authorizer.JWT.Claims["sub"])
	return tenantID, tenantID != ""
}

func jsonResponse(
	statusCode int,
	payload any,
) (events.APIGatewayV2HTTPResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("marshal HTTP response: %w", err)
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: statusCode,
		Headers: map[string]string{
			"content-type": "application/json",
		},
		Body: string(body),
	}, nil
}
