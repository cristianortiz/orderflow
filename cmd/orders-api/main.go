package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/cristianortiz/orderflow/internal/orders"
	"github.com/cristianortiz/orderflow/internal/transport/apigateway"
)

func main() {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("load AWS configuration: %v", err)
	}

	tableName := strings.TrimSpace(os.Getenv("ORDERS_TABLE_NAME"))
	if tableName == "" {
		log.Fatal("ORDERS_TABLE_NAME must be set")
	}

	client := dynamodb.NewFromConfig(cfg)
	store := orders.NewDynamoDBStore(client, tableName)
	handler := apigateway.NewHandler(store)

	lambda.Start(handler.Handle)
}
