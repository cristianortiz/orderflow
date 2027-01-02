package apigateway

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"

	"github.com/cristianortiz/orderflow/internal/orders"
)

const (
	createOrderRoute = "POST /orders"
	getOrderRoute    = "GET /orders/{id}"
)

type Handler struct {
	orders orders.Store
}

func NewHandler(orderStore orders.Store) *Handler {
	return &Handler{orders: orderStore}
}

func (h *Handler) Handle(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	log.Printf("orders-api invoked route=%q", req.RouteKey)

	switch req.RouteKey {
	case createOrderRoute:
		return h.createOrder(ctx, req)
	case getOrderRoute:
		return h.getOrder(ctx, req)
	default:
		return jsonResponse(http.StatusNotFound, map[string]string{
			"error": "route_not_found",
		})
	}
}
