package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
)

func handler(_ context.Context, _ json.RawMessage) (map[string]string, error) {
	log.Print("orders-api invoked")
	return map[string]string{
		"service": "orders-api",
		"status":  "ok",
	}, nil
}

func main() {
	lambda.Start(handler)
}
