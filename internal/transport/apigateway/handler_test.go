package apigateway

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/cristianortiz/orderflow/internal/orders"
)

type storeFake struct {
	createCalls int
	createErr   error
	createdFor  string
	created     orders.Order

	getCalls int
	getErr   error
	getFor   string
	getID    string
	order    orders.Order
}

func (s *storeFake) Create(_ context.Context, tenantID string, order orders.Order) error {
	s.createCalls++
	s.createdFor = tenantID
	s.created = order
	return s.createErr
}

func (s *storeFake) Get(_ context.Context, tenantID, orderID string) (orders.Order, error) {
	s.getCalls++
	s.getFor = tenantID
	s.getID = orderID
	return s.order, s.getErr
}

func TestHandlerCreateOrder(t *testing.T) {
	store := &storeFake{}
	handler := NewHandler(store)

	response, err := handler.Handle(context.Background(), authorizedRequest(
		createOrderRoute,
		`{"orderId":"order-1"}`,
	))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 201 {
		t.Fatalf("status = %d, want 201", response.StatusCode)
	}
	if store.createCalls != 1 || store.createdFor != "tenant-from-jwt" {
		t.Fatalf("Create called %d times for tenant %q", store.createCalls, store.createdFor)
	}
	if store.created.OrderID != "order-1" || store.created.Status != "CREATED" {
		t.Errorf("created order = %+v", store.created)
	}
	if store.created.CreatedAt.IsZero() {
		t.Error("created order has zero CreatedAt")
	}

	var responseOrder orders.Order
	if err := json.Unmarshal([]byte(response.Body), &responseOrder); err != nil {
		t.Fatalf("response body is invalid JSON: %v", err)
	}
	if responseOrder.OrderID != "order-1" {
		t.Errorf("response order ID = %q, want order-1", responseOrder.OrderID)
	}
}

func TestHandlerCreateOrderRejectsClientTenant(t *testing.T) {
	store := &storeFake{}
	handler := NewHandler(store)

	response, err := handler.Handle(context.Background(), authorizedRequest(
		createOrderRoute,
		`{"orderId":"order-1","tenantId":"attacker-tenant"}`,
	))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 400 {
		t.Fatalf("status = %d, want 400", response.StatusCode)
	}
	if store.createCalls != 0 {
		t.Fatalf("Create called %d times for invalid request", store.createCalls)
	}
}

func TestHandlerCreateOrderConflict(t *testing.T) {
	store := &storeFake{createErr: orders.ErrAlreadyExists}
	handler := NewHandler(store)

	response, err := handler.Handle(context.Background(), authorizedRequest(
		createOrderRoute,
		`{"orderId":"order-1"}`,
	))
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 409 {
		t.Fatalf("status = %d, want 409", response.StatusCode)
	}
}

func TestHandlerGetOrder(t *testing.T) {
	want := orders.Order{
		OrderID:   "order-1",
		Status:    "CREATED",
		CreatedAt: time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	store := &storeFake{order: want}
	handler := NewHandler(store)
	req := authorizedRequest(getOrderRoute, "")
	req.PathParameters = map[string]string{"id": "order-1"}

	response, err := handler.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if store.getCalls != 1 || store.getFor != "tenant-from-jwt" || store.getID != "order-1" {
		t.Fatalf("Get called with tenant=%q id=%q calls=%d", store.getFor, store.getID, store.getCalls)
	}
}

func TestHandlerGetOrderNotFound(t *testing.T) {
	store := &storeFake{getErr: orders.ErrNotFound}
	handler := NewHandler(store)
	req := authorizedRequest(getOrderRoute, "")
	req.PathParameters = map[string]string{"id": "missing"}

	response, err := handler.Handle(context.Background(), req)
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 404 {
		t.Fatalf("status = %d, want 404", response.StatusCode)
	}
}

func TestHandlerRejectsMissingJWTClaim(t *testing.T) {
	store := &storeFake{}
	handler := NewHandler(store)

	response, err := handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
		RouteKey: createOrderRoute,
		Body:     `{"orderId":"order-1"}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 401 {
		t.Fatalf("status = %d, want 401", response.StatusCode)
	}
	if store.createCalls != 0 {
		t.Fatalf("Create called %d times without a JWT claim", store.createCalls)
	}
}

func TestHandlerUnknownRoute(t *testing.T) {
	handler := NewHandler(&storeFake{})

	response, err := handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
		RouteKey: "DELETE /orders/order-1",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if response.StatusCode != 404 {
		t.Fatalf("status = %d, want 404", response.StatusCode)
	}
}

func authorizedRequest(routeKey, body string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RouteKey: routeKey,
		Body:     body,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"sub": "tenant-from-jwt"},
				},
			},
		},
	}
}

var _ orders.Store = (*storeFake)(nil)
