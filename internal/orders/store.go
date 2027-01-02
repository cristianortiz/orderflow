// Paquete orders define la estructura y la interfaz para el almacenamiento de órdenes en nuestro caso sera implementada con DynamoDB.
//
//	proporciona métodos para crear y obtener órdenes por tenantID y orderID.
package orders

import (
	"context"
	"errors"
	"time"
)

var (
	ErrAlreadyExists = errors.New("order already exists")
	ErrNotFound      = errors.New("order not found")
)

type Order struct {
	OrderID   string    `json:"orderId"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store interface {
	Create(ctx context.Context, tenantID string, order Order) error
	Get(ctx context.Context, tenantID, orderID string) (Order, error)
}
