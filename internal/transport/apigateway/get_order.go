package apigateway

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"github.com/cristianortiz/orderflow/internal/orders"
)

func (h *Handler) getOrder(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	tenantID, ok := tenantIDFromRequest(req)
	if !ok {
		return jsonResponse(http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
	}

	orderID := strings.TrimSpace(req.PathParameters["id"])
	if !validOrderID(orderID) {
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"error": "invalid_request",
		})
	}

	order, err := h.orders.Get(ctx, tenantID, orderID)
	if err != nil {
		if errors.Is(err, orders.ErrNotFound) {
			return jsonResponse(http.StatusNotFound, map[string]string{
				"error": "order_not_found",
			})
		}
		log.Printf("get order failed: %v", err)
		return jsonResponse(http.StatusInternalServerError, map[string]string{
			"error": "internal_error",
		})
	}

	return jsonResponse(http.StatusOK, order)
}
