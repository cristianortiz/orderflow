package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestHandlerReturnsHealthyService(t *testing.T) {
	got, err := handler(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if got["service"] != "orders-api" || got["status"] != "ok" {
		t.Fatalf("unexpected response: %#v", got)
	}
}
