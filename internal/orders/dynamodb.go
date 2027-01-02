package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// dynamoAPI es una interfaz privada de este archivo que declara solamente PutItem y Query, con las mismas firmas que el cliente SDK.
// Inyectarla permite hacer un fake en dynamodb_test.go; no inicialices AWS dentro de cada método del adaptador
type dynamoAPI interface {
	PutItem(
		context.Context,
		*dynamodb.PutItemInput,
		...func(*dynamodb.Options),
	) (*dynamodb.PutItemOutput, error)
	Query(
		context.Context,
		*dynamodb.QueryInput,
		...func(*dynamodb.Options),
	) (*dynamodb.QueryOutput, error)
}

// DynamoDBStore es una implementación de Store que utiliza DynamoDB como backend.
type DynamoDBStore struct {
	client    dynamoAPI
	tableName string
}

// NewDynamoDBStore crea una nueva instancia de DynamoDBStore con el cliente y el nombre de la tabla proporcionados.
func NewDynamoDBStore(client dynamoAPI, tableName string) *DynamoDBStore {
	return &DynamoDBStore{client: client, tableName: tableName}
}

// Asegura que DynamoDBStore implementa la interfaz Store y que dynamodb.Client implementa dynamoAPI.
var (
	_ Store     = (*DynamoDBStore)(nil)
	_ dynamoAPI = (*dynamodb.Client)(nil)
)

// dynamoOrderItem representa la estructura interna utilizada para almacenar órdenes en DynamoDB.
type dynamoOrderItem struct {
	PK         string `dynamodbav:"PK"`
	SK         string `dynamodbav:"SK"`
	EntityType string `dynamodbav:"entityType"`
	OrderID    string `dynamodbav:"orderId"`
	Status     string `dynamodbav:"status"`
	CreatedAt  string `dynamodbav:"createdAt"`
}

func (s *DynamoDBStore) Create(
	ctx context.Context,
	tenantID string,
	order Order,
) error {
	item := dynamoOrderItem{
		PK:         "TENANT#" + tenantID + "#ORDER#" + order.OrderID,
		SK:         "META",
		EntityType: "ORDER",
		OrderID:    order.OrderID,
		Status:     order.Status,
		CreatedAt:  order.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	// Marshal the order item into a map of DynamoDB attribute values.
	attributes, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal order for DynamoDB: %w", err)
	}

	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.tableName),
		Item:                attributes,
		ConditionExpression: aws.String("attribute_not_exists(PK) AND attribute_not_exists(SK)"),
	})
	if err != nil {
		// Handle errors from the PutItem operation.
		var conditional *types.ConditionalCheckFailedException
		// Check if the error is a conditional check failure, indicating the item already exists.
		if errors.As(err, &conditional) {
			return ErrAlreadyExists
		}
		return fmt.Errorf("put order in DynamoDB: %w", err)
	}
	return nil
}

// Get retrieves an order from DynamoDB based on the tenant ID and order ID. It returns ErrNotFound if the order does not exist.
func (s *DynamoDBStore) Get(
	ctx context.Context,
	tenantID, orderID string,
) (Order, error) {
	pk := "TENANT#" + tenantID + "#ORDER#" + orderID
	// Query DynamoDB for the order with the specified partition key and sort key.
	result, err := s.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND SK = :sk"),
		// Define the expression attribute values for the query.
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
			":sk": &types.AttributeValueMemberS{Value: "META"},
		},
		// Use a consistent read to ensure we get the latest data.
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return Order{}, fmt.Errorf("query order in DynamoDB: %w", err)
	}
	if len(result.Items) == 0 {
		return Order{}, ErrNotFound
	}

	var item dynamoOrderItem
	if err := attributevalue.UnmarshalMap(result.Items[0], &item); err != nil {
		return Order{}, fmt.Errorf("unmarshal order from DynamoDB: %w", err)
	}
	// Parse the createdAt timestamp from the DynamoDB item.
	createdAt, err := time.Parse(time.RFC3339Nano, item.CreatedAt)
	if err != nil {
		return Order{}, fmt.Errorf("parse order createdAt from DynamoDB: %w", err)
	}

	return Order{
		OrderID:   item.OrderID,
		Status:    item.Status,
		CreatedAt: createdAt,
	}, nil
}
