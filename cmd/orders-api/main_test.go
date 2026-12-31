package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestHandlerRoutes(t *testing.T) {
	tests := []struct {
		name       string
		routeKey   string
		pathParams map[string]string
		statusCode int
		want       map[string]string
	}{
		{
			name:       "create route is an integration stub",
			routeKey:   "POST /orders",
			statusCode: 200,
			want: map[string]string{
				"service":     "orders-api",
				"status":      "integration-test",
				"persistence": "pending-day-5",
			},
		},
		{
			name:       "get route echoes requested id without reading storage",
			routeKey:   "GET /orders/{id}",
			pathParams: map[string]string{"id": "order-test-1"},
			statusCode: 200,
			want: map[string]string{
				"requestedOrderId": "order-test-1",
				"persistence":      "pending-day-5",
			},
		},
		{
			name:       "unknown route is not found",
			routeKey:   "DELETE /orders/{id}",
			statusCode: 404,
			want:       map[string]string{"error": "route_not_found"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := handler(context.Background(), events.APIGatewayV2HTTPRequest{
				Version:        "2.0",
				RouteKey:       test.routeKey,
				PathParameters: test.pathParams,
			})
			if err != nil {
				t.Fatalf("handler returned error: %v", err)
			}
			if got.StatusCode != test.statusCode {
				t.Fatalf("status = %d, want %d", got.StatusCode, test.statusCode)
			}
			if got.Headers["content-type"] != "application/json" {
				t.Fatalf("content-type = %q, want application/json", got.Headers["content-type"])
			}

			var body map[string]string
			if err := json.Unmarshal([]byte(got.Body), &body); err != nil {
				t.Fatalf("response body is not valid JSON: %v", err)
			}
			for key, want := range test.want {
				if body[key] != want {
					t.Errorf("body[%q] = %q, want %q", key, body[key], want)
				}
			}
		})
	}
}
