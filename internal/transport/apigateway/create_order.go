package apigateway

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/cristianortiz/orderflow/internal/orders"
)

func (h *Handler) createOrder(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	tenantID, ok := tenantIDFromRequest(req)
	if !ok {
		return jsonResponse(http.StatusUnauthorized, map[string]string{
			"error": "unauthorized",
		})
	}

	orderID, err := decodeOrderID(req)
	if err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]string{
			"error": "invalid_request",
		})
	}

	order := orders.Order{
		OrderID:   orderID,
		Status:    "CREATED",
		CreatedAt: time.Now().UTC(),
	}
	if err := h.orders.Create(ctx, tenantID, order); err != nil {
		if errors.Is(err, orders.ErrAlreadyExists) {
			return jsonResponse(http.StatusConflict, map[string]string{
				"error": "order_already_exists",
			})
		}
		log.Printf("create order failed: %v", err)
		return jsonResponse(http.StatusInternalServerError, map[string]string{
			"error": "internal_error",
		})
	}

	return jsonResponse(http.StatusCreated, order)
}

func decodeOrderID(req events.APIGatewayV2HTTPRequest) (string, error) {
	body := []byte(req.Body)
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(req.Body)
		if err != nil {
			return "", err
		}
		body = decoded
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	var input struct {
		OrderID string `json:"orderId"`
	}
	if err := decoder.Decode(&input); err != nil {
		return "", err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return "", errors.New("request body must contain one JSON object")
	}

	orderID := strings.TrimSpace(input.OrderID)
	if !validOrderID(orderID) {
		return "", errors.New("orderId must contain 1-64 letters, digits, underscores, or hyphens")
	}
	return orderID, nil
}

func validOrderID(orderID string) bool {
	if len(orderID) == 0 || len(orderID) > 64 {
		return false
	}
	for _, character := range orderID {
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}
