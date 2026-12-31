package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func handler(_ context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// No registrar headers, body ni claims: pueden contener datos sensibles.
	log.Printf("orders-api invoked route=%q", req.RouteKey)

	switch req.RouteKey {
	case "POST /orders":
		return jsonResponse(http.StatusOK, map[string]string{
			"service":     "orders-api",
			"status":      "integration-test",
			"persistence": "pending-day-5",
		})
	case "GET /orders/{id}":
		return jsonResponse(http.StatusOK, map[string]string{
			"service":          "orders-api",
			"status":           "integration-test",
			"requestedOrderId": req.PathParameters["id"],
			"persistence":      "pending-day-5",
		})
	default:
		return jsonResponse(http.StatusNotFound, map[string]string{
			"error": "route_not_found",
		})
	}
}

func jsonResponse(statusCode int, payload map[string]string) (events.APIGatewayV2HTTPResponse, error) {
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

func main() {
	lambda.Start(handler)
}
