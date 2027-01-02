package orders

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type dynamoClientFake struct {
	putInput   *dynamodb.PutItemInput
	putErr     error
	queryInput *dynamodb.QueryInput
	queryOut   *dynamodb.QueryOutput
	queryErr   error
}

func (f *dynamoClientFake) PutItem(
	_ context.Context,
	input *dynamodb.PutItemInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.PutItemOutput, error) {
	f.putInput = input
	return &dynamodb.PutItemOutput{}, f.putErr
}

func (f *dynamoClientFake) Query(
	_ context.Context,
	input *dynamodb.QueryInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.QueryOutput, error) {
	f.queryInput = input
	if f.queryOut == nil {
		return &dynamodb.QueryOutput{}, f.queryErr
	}
	return f.queryOut, f.queryErr
}

func TestDynamoDBStoreCreate(t *testing.T) {
	fake := &dynamoClientFake{}
	store := NewDynamoDBStore(fake, "orders-test")
	order := Order{
		OrderID:   "order-1",
		Status:    "CREATED",
		CreatedAt: time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
	}

	err := store.Create(context.Background(), "tenant-1", order)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := *fake.putInput.TableName; got != "orders-test" {
		t.Errorf("TableName = %q, want orders-test", got)
	}
	if got := *fake.putInput.ConditionExpression; got !=
		"attribute_not_exists(PK) AND attribute_not_exists(SK)" {
		t.Errorf("ConditionExpression = %q", got)
	}
	assertStringAttribute(t, fake.putInput.Item, "PK", "TENANT#tenant-1#ORDER#order-1")
	assertStringAttribute(t, fake.putInput.Item, "SK", "META")
	assertStringAttribute(t, fake.putInput.Item, "entityType", "ORDER")
	assertStringAttribute(t, fake.putInput.Item, "orderId", "order-1")
	assertStringAttribute(t, fake.putInput.Item, "status", "CREATED")
	assertStringAttribute(t, fake.putInput.Item, "createdAt", "2027-01-01T12:00:00Z")
}

func TestDynamoDBStoreCreateMapsConditionalFailure(t *testing.T) {
	fake := &dynamoClientFake{
		putErr: &types.ConditionalCheckFailedException{},
	}
	store := NewDynamoDBStore(fake, "orders-test")

	err := store.Create(context.Background(), "tenant-1", Order{OrderID: "order-1"})
	if !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("Create() error = %v, want ErrAlreadyExists", err)
	}
}

func TestDynamoDBStoreCreatePropagatesUnexpectedError(t *testing.T) {
	wantErr := errors.New("temporary DynamoDB failure")
	fake := &dynamoClientFake{putErr: wantErr}
	store := NewDynamoDBStore(fake, "orders-test")

	err := store.Create(context.Background(), "tenant-1", Order{OrderID: "order-1"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Create() error = %v, want wrapped original error", err)
	}
}

func TestDynamoDBStoreGet(t *testing.T) {
	item, err := attributevalue.MarshalMap(map[string]string{
		"PK":         "TENANT#tenant-1#ORDER#order-1",
		"SK":         "META",
		"entityType": "ORDER",
		"orderId":    "order-1",
		"status":     "CREATED",
		"createdAt":  "2027-01-01T12:00:00Z",
	})
	if err != nil {
		t.Fatalf("MarshalMap() error = %v", err)
	}
	fake := &dynamoClientFake{
		queryOut: &dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{item},
		},
	}
	store := NewDynamoDBStore(fake, "orders-test")

	got, err := store.Get(context.Background(), "tenant-1", "order-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.OrderID != "order-1" || got.Status != "CREATED" {
		t.Errorf("Get() = %+v, want order-1 in CREATED status", got)
	}
	if !got.CreatedAt.Equal(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("CreatedAt = %v, want 2027-01-01T12:00:00Z", got.CreatedAt)
	}
	if got := *fake.queryInput.TableName; got != "orders-test" {
		t.Errorf("TableName = %q, want orders-test", got)
	}
	if got := fake.queryInput.ExpressionAttributeValues[":pk"].(*types.AttributeValueMemberS).Value; got !=
		"TENANT#tenant-1#ORDER#order-1" {
		t.Errorf(":pk = %q", got)
	}
	if got := fake.queryInput.ExpressionAttributeValues[":sk"].(*types.AttributeValueMemberS).Value; got != "META" {
		t.Errorf(":sk = %q, want META", got)
	}
}

func TestDynamoDBStoreGetNotFound(t *testing.T) {
	store := NewDynamoDBStore(&dynamoClientFake{}, "orders-test")

	_, err := store.Get(context.Background(), "tenant-1", "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want ErrNotFound", err)
	}
}

func assertStringAttribute(
	t *testing.T,
	item map[string]types.AttributeValue,
	key, want string,
) {
	t.Helper()
	value, ok := item[key].(*types.AttributeValueMemberS)
	if !ok {
		t.Fatalf("item[%q] has type %T, want string attribute", key, item[key])
	}
	if value.Value != want {
		t.Errorf("item[%q] = %q, want %q", key, value.Value, want)
	}
}
